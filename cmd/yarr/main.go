package main

import (
	"bufio"
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/davidkuridza/yarr/src/assets"
	"github.com/davidkuridza/yarr/src/client"
	"github.com/davidkuridza/yarr/src/server"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/worker"
)

var (
	Version string = "0.0"
	GitHash string = "unknown"
)

func opt(envVar, defaultValue string) string {
	value := os.Getenv(envVar)
	if value != "" {
		return value
	}
	return defaultValue
}

func parseAuthfile(authfile io.Reader) (string, string, error) {
	var username, password string
	if scanner := bufio.NewScanner(authfile); scanner.Scan() {
		line := scanner.Text()
		parts := strings.SplitN(line, ":", 2)
		if len(parts) != 2 {
			return "", "", errors.New("wrong syntax (expected `username:password`)")
		}
		username = strings.TrimSpace(parts[0])
		password = strings.TrimSpace(parts[1])

		if username == "" || password == "" {
			return "", "", errors.New("missing username and/or password")
		}
	} else {
		return "", "", errors.New("empty auth line")
	}
	return username, password, nil
}

func resolveDuration(raw string) (time.Duration, error) {
	if raw == "" {
		raw = "30s"
	}

	duration, err := time.ParseDuration(raw)
	if err != nil {
		return 0, fmt.Errorf("resolve duration: %w", err)
	}
	if duration <= 0 {
		return 0, errors.New("must be greater than zero")
	}
	return duration, nil
}

func main() {
	if err := run(context.Background()); err != nil {
		slog.ErrorContext(context.Background(), "yarr stopped", "error", err)
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	ctx, stop := signal.NotifyContext(ctx, os.Interrupt, syscall.SIGTERM)
	defer stop()
	context.AfterFunc(ctx, stop)

	var addr, db, authfile, auth, basepath, clientTimeout string
	var ver bool

	flag.CommandLine.SetOutput(os.Stdout)
	flag.StringVar(
		&addr,
		"addr",
		opt("YARR_ADDR", "127.0.0.1:7070"),
		"listen `address` (host:port or unix:/path/socket)\n(env: YARR_ADDR)",
	)
	flag.StringVar(
		&basepath,
		"base",
		opt("YARR_BASE", ""),
		"`path` prefix for the service url, e.g. /news\n(env: YARR_BASE)",
	)
	flag.StringVar(
		&authfile,
		"auth-file",
		opt("YARR_AUTHFILE", ""),
		"`path` to a file with username:password,\ntakes precedence over -auth\n(env: YARR_AUTHFILE)",
	)
	flag.StringVar(
		&auth,
		"auth",
		opt("YARR_AUTH", ""),
		"credentials as `username:password`\n(env: YARR_AUTH)",
	)
	flag.StringVar(&db, "db", opt("YARR_DB", ""), "storage database `path`\n(env: YARR_DB)")
	flag.StringVar(
		&clientTimeout,
		"client-timeout",
		opt("YARR_CLIENT_TIMEOUT", "30s"),
		"overall HTTP `timeout` for feed and site fetches, e.g. 120s or 2m\n(env: YARR_CLIENT_TIMEOUT)",
	)
	flag.BoolVar(&ver, "version", false, "print version and exit")
	flag.Parse()

	if ver {
		_, _ = fmt.Fprintf(os.Stdout, "%s (%s)\n", Version, GitHash)
		return nil
	}

	slog.SetDefault(slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelDebug})))

	if db == "" {
		configPath, err := os.UserConfigDir()
		if err != nil {
			return fmt.Errorf("get config directory: %w", err)
		}

		storagePath := filepath.Join(configPath, "yarr")
		if err := os.MkdirAll(storagePath, 0o750); err != nil {
			return fmt.Errorf("create config directory: %w", err)
		}
		db = filepath.Join(storagePath, "storage.db")
	}
	slog.InfoContext(ctx, "using db file", "path", db)

	var err error

	var username, password string
	if authfile != "" {
		f, err := os.Open(authfile) //nolint:gosec
		if err != nil {
			return fmt.Errorf("open auth file: %w", err)
		}
		defer func() { _ = f.Close() }()
		username, password, err = parseAuthfile(f)
		if err != nil {
			return fmt.Errorf("parse auth file: %w", err)
		}
	} else if auth != "" {
		username, password, err = parseAuthfile(strings.NewReader(auth))
		if err != nil {
			return fmt.Errorf("parse auth literal: %w", err)
		}
	}

	store, err := storage.New(db)
	if err != nil {
		return fmt.Errorf("initialise database: %w", err)
	}

	timeoutDuration, err := resolveDuration(clientTimeout)
	if err != nil {
		return fmt.Errorf("invalid client timeout: %w", err)
	}

	httpTimeout := client.DefaultTimeout()
	httpTimeout.Request = timeoutDuration
	httpTimeout.ResponseHeader = 0
	httpClient := client.NewBuilder().
		Timeout(httpTimeout).
		Middleware(
			client.UserAgent("Yarr/"+Version),
			client.ConditionalRequests(worker.NewFeedStateStore(store)),
		).
		Build()

	srv := server.NewServer(addr)
	srv.StaticFS = assets.StaticFS()
	srv.Template = assets.Templates()

	if basepath != "" {
		srv.BasePath = "/" + strings.Trim(basepath, "/")
	}

	wrk := worker.NewWorker(store, httpClient)

	if username != "" && password != "" {
		srv.Auth = server.NewLocalAuthProvider(username, password, basepath)
	}
	srv.Storage = server.NewLocalStorage(store)
	srv.Scheduler = wrk
	srv.Ingestor = wrk

	slog.InfoContext(ctx, "starting server", "addr", srv.GetAddr())

	wrk.StartFeedCleaner()
	wrk.SetRefreshRate(store.GetSettings().RefreshRate) //nolint:contextcheck
	if err := srv.Start(ctx); err != nil {
		return fmt.Errorf("run server: %w", err)
	}
	return nil
}
