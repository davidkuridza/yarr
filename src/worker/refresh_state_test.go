package worker

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davidkuridza/yarr/src/client"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

type failingStorage struct {
	storage.Storage

	fail atomic.Bool
}

func (s *failingStorage) CreateItems(items []model.Item) bool {
	return !s.fail.Load() && s.Storage.CreateItems(items)
}

func refreshAndWait(t *testing.T, w *Worker) {
	t.Helper()
	w.RefreshFeeds(t.Context())
	deadline := time.Now().Add(time.Minute)
	for w.FeedsPending() != 0 {
		if time.Now().After(deadline) {
			t.Fatal("refresh timed out")
		}
		time.Sleep(time.Millisecond)
	}
}

func TestRefreshSavesValidators(t *testing.T) {
	t.Parallel()

	const (
		newETag = `"new"`
		newLmod = "Thu, 07 May 2026 08:09:10 GMT"
		oldETag = `"old"`
		oldLmod = "Wed, 04 Mar 2026 05:06:07 GMT"
		full    = `<rss version="2.0"><channel><link>/site</link><item><guid>1</guid><title>One</title></item></channel></rss>`
		empty   = `<rss version="2.0"><channel><link>/site</link></channel></rss>`
		cutOff  = `<rss version="2.0"><channel><item><guid>1</gu`
	)

	for _, tc := range []struct {
		name      string
		status    int
		etag      string
		lmod      string
		body      string
		seed      bool
		failStore bool
		wantETag  string
		wantLmod  string
		wantSaved bool
	}{
		{name: "cut-off body", status: http.StatusOK, etag: newETag, lmod: newLmod, body: cutOff},
		{
			name: "items not stored", status: http.StatusOK, etag: newETag, lmod: newLmod, body: full,
			seed: true, failStore: true, wantETag: oldETag, wantLmod: oldLmod,
		},
		{name: "success", status: http.StatusOK, etag: newETag, lmod: newLmod, body: full, wantETag: newETag, wantLmod: newLmod, wantSaved: true},
		{name: "no items", status: http.StatusOK, etag: newETag, lmod: newLmod, body: empty, wantETag: newETag, wantLmod: newLmod, wantSaved: true},
		{name: "no validators", status: http.StatusOK, body: full, seed: true, wantETag: oldETag, wantLmod: oldLmod},
		{name: "not a 200", status: http.StatusNonAuthoritativeInfo, etag: newETag, body: full},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var ifNoneMatch atomic.Value
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// the favicon lookup hits this server too
				if r.URL.Path != "/feed" {
					http.NotFound(w, r)
					return
				}
				ifNoneMatch.Store(r.Header.Get("If-None-Match"))
				w.Header().Set("ETag", tc.etag)
				w.Header().Set("Last-Modified", tc.lmod)
				w.WriteHeader(tc.status)
				_, _ = w.Write([]byte(tc.body))
			}))
			defer srv.Close()

			// a file, because every ":memory:" connection is a separate database
			store, err := storage.New(filepath.Join(t.TempDir(), "yarr.db"))
			if err != nil {
				t.Fatal(err)
			}
			defer func() { _ = store.Close() }()
			db := &failingStorage{Storage: store}
			db.fail.Store(tc.failStore)
			feed := db.CreateFeed(model.CreateFeedParams{FeedLink: srv.URL + "/feed"})
			if tc.seed {
				etag, lmod := oldETag, oldLmod
				if _, err := db.UpdateFeedState(feed.Id, model.UpdateFeedStateParams{HTTPEtag: &etag, HTTPLastModified: &lmod}); err != nil {
					t.Fatal(err)
				}
			}

			c := srv.Client()
			c.Transport = client.ConditionalRequests(NewFeedStateStore(db), c.Transport)
			w := NewWorker(db, c)
			state := func() *model.FeedState {
				t.Helper()
				state, err := db.GetFeedState(feed.Id)
				if err != nil {
					t.Fatal(err)
				}
				return state
			}

			refreshAndWait(t, w)
			got := state()
			if got.HTTPEtag != tc.wantETag || got.HTTPLastModified != tc.wantLmod {
				t.Errorf("validators = %q, %q; want %q, %q", got.HTTPEtag, got.HTTPLastModified, tc.wantETag, tc.wantLmod)
			}
			if saved := got.LastRefreshed.Unix() != 0; saved != tc.wantSaved {
				t.Errorf("LastRefreshed = %v; want set: %v", got.LastRefreshed, tc.wantSaved)
			}
			if tc.failStore && got.LastError == "" {
				t.Error("LastError is empty; want the storage failure")
			}

			db.fail.Store(false)
			refreshAndWait(t, w)
			if sent := ifNoneMatch.Load(); sent != tc.wantETag {
				t.Errorf("If-None-Match = %q; want %q", sent, tc.wantETag)
			}
			if tc.failStore {
				got = state()
				if got.HTTPEtag != newETag || got.LastError != "" || len(db.ListItems(model.ItemFilter{}, 10, false, false)) != 1 {
					t.Errorf("after retry: etag %q, error %q, items %d; want %q, none, 1", got.HTTPEtag, got.LastError, len(db.ListItems(model.ItemFilter{}, 10, false, false)), newETag)
				}
			}
		})
	}
}
