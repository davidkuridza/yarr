package main

import (
	"bufio"
	"cmp"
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

func getFlagEnv(fs *flag.FlagSet, p *string, name, env, def, usage string) {
	fs.StringVar(p, name, def, usage+"\nenv: "+env)
	*p = cmp.Or(os.Getenv(env), def)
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

	var addr, db, authfile, auth, basepath string
	var version bool

	getFlagEnv(flag.CommandLine, &addr,
		"addr", "YARR_ADDR", "127.0.0.1:7070",
		"listen on `address`, host:port or unix:/path/socket",
	)
	getFlagEnv(flag.CommandLine, &basepath,
		"base", "YARR_BASE", "",
		"serve under a `path` prefix, e.g. /news",
	)
	getFlagEnv(flag.CommandLine, &authfile,
		"auth-file", "YARR_AUTHFILE", "",
		"read username:password from the file at `path`, overrides -auth and YARR_AUTH",
	)
	getFlagEnv(flag.CommandLine, &auth,
		"auth", "YARR_AUTH", "",
		"require this login, as `username:password`",
	)
	getFlagEnv(flag.CommandLine, &db,
		"db", "YARR_DB", "",
		"database file `path`, default yarr/storage.db in the user config directory",
	)
	flag.BoolVar(&version, "version", false, "print version and exit")
	flag.Usage = func() {
		_, _ = fmt.Fprint(flag.CommandLine.Output(), "yarr is a web-based feed reader.\n\n"+
			"Usage: yarr [flags]\n\n"+
			"A flag overrides its environment variable, which overrides the default.\n\n",
		)
		flag.PrintDefaults()
	}
	flag.Parse()

	if version {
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

	httpClient := client.NewBuilder().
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
