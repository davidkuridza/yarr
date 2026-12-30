package server

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

// ErrNotStored means a feed or folder could not be written to storage.
var ErrNotStored = errors.New("not stored")

type FeedScheduler interface {
	FeedsPending() int32
	RefreshFeeds(ctx context.Context)
	SetRefreshRate(minutes int64)
}

type FeedLink struct {
	URL   string `json:"url"`
	Title string `json:"title"`
}

type AddFeedResult struct {
	Feed    *model.Feed
	Choices []FeedLink
}

type FeedIngestor interface {
	AddFeed(ctx context.Context, store storage.Storage, feed FeedLink) (AddFeedResult, error)
	AddOPML(ctx context.Context, store storage.Storage, file io.Reader) error
}

// readHeaderTimeout stops slow clients from holding connections open (Slowloris).
const readHeaderTimeout = 10 * time.Second

// shutdownTimeout is above the 5s after which Shutdown drops a connection that sent nothing,
// and below the 10s after which Docker kills the container.
const shutdownTimeout = 8 * time.Second

type Server struct {
	Addr     string
	BasePath string
	Hosts    []string

	Storage   StorageProvider
	Scheduler FeedScheduler
	Ingestor  FeedIngestor

	StaticFS fs.FS
	Template *template.Template
}

func NewServer(addr string) *Server {
	return &Server{
		Addr: addr,
	}
}

func (h *Server) GetAddr() string {
	return "http://" + h.Addr + h.BasePath
}

func (s *Server) Start(ctx context.Context) error {
	var ln net.Listener
	var err error

	listenCtx := context.WithoutCancel(ctx)
	if path, isUnix := strings.CutPrefix(s.Addr, "unix:"); isUnix {
		err = os.Remove(path)
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			slog.WarnContext(ctx, "remove old socket", "error", err)
		}
		ln, err = (&net.ListenConfig{}).Listen(listenCtx, "unix", path)
	} else {
		ln, err = (&net.ListenConfig{}).Listen(listenCtx, "tcp", s.Addr)
	}

	if err != nil {
		return fmt.Errorf("listen: %w", err)
	}

	httpserver := &http.Server{
		Handler:           s.Handler(),
		ReadHeaderTimeout: readHeaderTimeout,
		ErrorLog:          slog.NewLogLogger(slog.Default().Handler(), slog.LevelError),
	}
	done := make(chan error, 1)
	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(listenCtx, shutdownTimeout)
		defer cancel()
		done <- httpserver.Shutdown(shutdownCtx)
	}()

	if err := httpserver.Serve(ln); !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("serve: %w", err)
	}
	if err := <-done; err != nil {
		return fmt.Errorf("shut down: %w", err)
	}
	return nil
}

func (s *Server) db(r *http.Request) storage.Storage {
	return s.Storage.GetStorage(r)
}
