package worker

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/davidkuridza/yarr/src/server"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

const feedFixture = `<?xml version="1.0"?>
	<rss version="2.0">
		<channel>
			<title>RSS Title</title>
			<link>http://example.com</link>
			<item>
				<title>Item 1</title>
				<link>http://example.com/1</link>
			</item>
		</channel>
	</rss>`

func TestAddFeedTitle(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name     string
		override string
		want     string
	}{
		{name: "rss title", want: "RSS Title"},
		{name: "override", override: "Override Title", want: "Override Title"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db := newTestDB(t)
			feedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/rss+xml")
				_, _ = w.Write([]byte(feedFixture))
			}))
			defer feedSrv.Close()

			w := NewWorker(db, feedSrv.Client())
			result, err := w.AddFeed(context.Background(), db, server.FeedLink{
				URL:   feedSrv.URL,
				Title: tc.override,
			})
			if err != nil {
				t.Fatal(err)
			}
			if result.Feed == nil {
				t.Fatal("expected a feed, got nil")
			}
			if result.Feed.Title != tc.want {
				t.Errorf("title = %q; want %q", result.Feed.Title, tc.want)
			}
			if items := len(db.ListItems(model.ItemFilter{}, 2, false, false)); items != 1 {
				t.Errorf("stored items = %d; want 1", items)
			}
		})
	}
}

func TestAddFeedCreateItemsFailure(t *testing.T) {
	t.Parallel()

	db := &failingStorage{Storage: newTestDB(t)}
	db.fail.Store(true)
	feedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(feedFixture))
	}))
	defer feedSrv.Close()

	w := NewWorker(db, feedSrv.Client())
	result, err := w.AddFeed(t.Context(), db, server.FeedLink{URL: feedSrv.URL})
	if err != nil {
		t.Fatal(err)
	}
	state, err := db.GetFeedState(result.Feed.Id)
	if err != nil {
		t.Fatal(err)
	}
	if state.LastError != "failed to save items" {
		t.Errorf("LastError = %q; want the storage failure", state.LastError)
	}
}

func TestAddFeedChoices(t *testing.T) {
	t.Parallel()

	db := newTestDB(t)
	pageSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		_, _ = w.Write([]byte(`<html><head>
			<link rel="alternate" type="application/rss+xml" title="First" href="http://example.com/one.xml">
			<link rel="alternate" type="application/atom+xml" title="Second" href="http://example.com/two.xml">
		</head></html>`))
	}))
	defer pageSrv.Close()

	w := NewWorker(db, pageSrv.Client())
	result, err := w.AddFeed(context.Background(), db, server.FeedLink{URL: pageSrv.URL})
	if err != nil {
		t.Fatal(err)
	}
	if result.Feed != nil {
		t.Errorf("expected no feed, got %+v", result.Feed)
	}
	if len(result.Choices) != 2 {
		t.Fatalf("choices = %d; want 2", len(result.Choices))
	}
}

type unwritableStorage struct {
	storage.Storage

	feeds, folders bool // which of the two can still be created
}

func (s unwritableStorage) CreateFeed(params model.CreateFeedParams) *model.Feed {
	if !s.feeds {
		return nil
	}
	return s.Storage.CreateFeed(params)
}

func (s unwritableStorage) CreateFolder(title string) *model.Folder {
	if !s.folders {
		return nil
	}
	return s.Storage.CreateFolder(title)
}

func TestAddFeedNotStored(t *testing.T) {
	t.Parallel()

	db := unwritableStorage{Storage: newTestDB(t)}
	feedSrv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = w.Write([]byte(feedFixture))
	}))
	defer feedSrv.Close()

	w := NewWorker(db, feedSrv.Client())
	_, err := w.AddFeed(t.Context(), db, server.FeedLink{URL: feedSrv.URL})
	if !errors.Is(err, server.ErrNotStored) {
		t.Errorf("error = %v; want ErrNotStored", err)
	}
}

func TestAddOPMLNotStored(t *testing.T) {
	t.Parallel()

	const doc = `<opml version="1.1"><body>
		<outline text="Folder"><outline type="rss" text="In folder" xmlUrl="http://127.0.0.1:0/a"/></outline>
		<outline type="rss" text="Top" xmlUrl="http://127.0.0.1:0/b"/>
	</body></opml>`

	for _, tc := range []struct {
		name           string
		feeds, folders bool
		want           int
	}{
		{name: "no folders", feeds: true, want: 2},
		{name: "no feeds", folders: true, want: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			db := newTestDB(t)
			// The refresh the import starts has its own, empty storage.
			w := NewWorker(newTestDB(t), http.DefaultClient)
			err := w.AddOPML(t.Context(), unwritableStorage{Storage: db, feeds: tc.feeds, folders: tc.folders}, strings.NewReader(doc))
			if !errors.Is(err, server.ErrNotStored) {
				t.Errorf("error = %v; want ErrNotStored", err)
			}
			if got := len(db.ListFeeds()); got != tc.want {
				t.Errorf("stored feeds = %d; want %d", got, tc.want)
			}
		})
	}
}
