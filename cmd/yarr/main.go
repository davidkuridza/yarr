package main

import (
	"cmp"
	"context"
	"flag"
	"fmt"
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

func basePath(path string) string {
	return strings.TrimRight("/"+strings.Trim(path, "/"), "/")
}

func getFlagEnv(fs *flag.FlagSet, p *string, name, env, def, usage string) {
	fs.StringVar(p, name, def, usage+"\nenv: "+env)
	*p = cmp.Or(os.Getenv(env), def)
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

	var addr, db, basepath, hosts string
	var version bool

	getFlagEnv(flag.CommandLine, &addr,
		"addr", "YARR_ADDR", "127.0.0.1:7070",
		"listen on `address`, host:port or unix:/path/socket",
	)
	getFlagEnv(flag.CommandLine, &basepath,
		"base", "YARR_BASE", "",
		"serve under a `path` prefix, e.g. /news",
	)
	getFlagEnv(flag.CommandLine, &hosts,
		"host", "YARR_HOSTS", "",
		"comma-separated host `names` to answer to, besides localhost, IP addresses and the -addr host",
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

	store, err := storage.New(db)
	if err != nil {
		return fmt.Errorf("initialise database: %w", err)
	}

	srv := server.NewServer(addr)
	srv.StaticFS = assets.StaticFS()
	srv.Template = assets.Templates()
	srv.Hosts = strings.Split(hosts, ",")

	srv.BasePath = basePath(basepath)

	wrk := worker.NewWorker(
		store,
		client.New(Version, worker.NewFeedStateStore(store)),
	)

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
