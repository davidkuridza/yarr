package server

import (
	"context"
	"errors"
	"html/template"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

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

type Server struct {
	Addr     string
	BasePath string

	Storage   StorageProvider
	Scheduler FeedScheduler
	Auth      AuthProvider
	Ingestor  FeedIngestor

	StaticFS fs.FS
	Template *template.Template

	crawlClient *http.Client

	// https
	CertFile string
	KeyFile  string
}

func NewServer(addr string) *Server {
	return &Server{
		Addr:        addr,
		crawlClient: newCrawlClient(),
	}
}

func (h *Server) GetAddr() string {
	proto := "http"
	if h.CertFile != "" && h.KeyFile != "" {
		proto = "https"
	}
	return proto + "://" + h.Addr + h.BasePath
}

func (s *Server) Start() {
	var ln net.Listener
	var err error

	if path, isUnix := strings.CutPrefix(s.Addr, "unix:"); isUnix {
		err = os.Remove(path)
		if err != nil {
			log.Print(err)
		}
		ln, err = (&net.ListenConfig{}).Listen(context.Background(), "unix", path)
	} else {
		ln, err = (&net.ListenConfig{}).Listen(context.Background(), "tcp", s.Addr)
	}

	if err != nil {
		log.Fatal(err)
	}

	httpserver := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: readHeaderTimeout}
	if s.CertFile != "" && s.KeyFile != "" {
		err = httpserver.ServeTLS(ln, s.CertFile, s.KeyFile)
		_ = ln.Close()
	} else {
		err = httpserver.Serve(ln)
	}

	if !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

func (s *Server) db(r *http.Request) storage.Storage {
	return s.Storage.GetStorage(r)
}
