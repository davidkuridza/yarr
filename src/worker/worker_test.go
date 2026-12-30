package worker

import (
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

func TestSetRefreshRate(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		minutes int64
		running bool
	}{
		{name: "positive", minutes: 5, running: true},
		{name: "off", minutes: 0},
		{name: "negative", minutes: -1},
		{name: "overflow", minutes: math.MaxInt64},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			w := NewWorker(nil, nil)
			t.Cleanup(func() { w.SetRefreshRate(0) })
			w.SetRefreshRate(5)
			w.SetRefreshRate(tc.minutes)
			if running := w.stopper != nil; running != tc.running {
				t.Errorf("running = %v; want %v", running, tc.running)
			}
		})
	}
}

func TestSetRefreshRateConcurrent(t *testing.T) {
	t.Parallel()

	w := NewWorker(nil, nil)
	var wg sync.WaitGroup
	for range 20 {
		wg.Go(func() { w.SetRefreshRate(5) })
	}
	wg.Wait()
	w.SetRefreshRate(0)
}

type listingStorage struct {
	storage.Storage

	onList func()
}

func (s listingStorage) ListFeeds() []model.Feed {
	s.onList()
	return s.Storage.ListFeeds()
}

func TestRefreshFeedsDuringRefresh(t *testing.T) {
	t.Parallel()

	const added = 6 // more than the first round's queue and workers can hold
	var fetched atomic.Int32
	started, release := make(chan struct{}), make(chan struct{})
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/first" {
			select {
			case started <- struct{}{}:
				<-release
			default: // the second round
			}
		} else {
			fetched.Add(1)
		}
		_, _ = fmt.Fprint(w, `<rss version="2.0"><channel><title>Test</title></channel></rss>`)
	}))
	defer srv.Close()

	store, err := storage.New(filepath.Join(t.TempDir(), "yarr.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = store.Close() })
	store.CreateFeed(model.CreateFeedParams{FeedLink: srv.URL + "/first"})

	var w *Worker
	var lists, pendingBetweenRounds atomic.Int32
	w = NewWorker(listingStorage{Storage: store, onList: func() {
		if lists.Add(1) == 2 {
			pendingBetweenRounds.Store(w.FeedsPending())
		}
	}}, srv.Client())

	w.RefreshFeeds(t.Context())
	select {
	case <-started:
	case <-time.After(time.Minute):
		t.Fatal("first feed was not fetched")
	}
	for i := range added {
		store.CreateFeed(model.CreateFeedParams{FeedLink: fmt.Sprintf("%s/%d", srv.URL, i)})
	}
	w.RefreshFeeds(t.Context())
	close(release)

	deadline := time.Now().Add(time.Minute)
	for w.FeedsPending() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("refresh did not finish")
		}
		time.Sleep(time.Millisecond)
	}
	if got := fetched.Load(); got != added {
		t.Errorf("fetched %d added feeds; want %d", got, added)
	}
	if pendingBetweenRounds.Load() == 0 {
		t.Error("refresh looked finished between rounds")
	}
}
