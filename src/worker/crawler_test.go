package worker

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/davidkuridza/yarr/src/storage/model"
)

func TestDiscoverFeedLinkCycle(t *testing.T) {
	t.Parallel()

	var requests atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Stop the infinite recursion so the test itself terminates.
		if requests.Add(1) > 5 {
			http.Error(w, "request limit reached", http.StatusInternalServerError)
			return
		}

		target := "/a"
		if r.URL.Path == "/a" {
			target = "/b"
		}
		w.Header().Set("Content-Type", "text/html")
		_, _ = fmt.Fprintf(w, `<html><head><link rel="alternate" type="application/rss+xml" href="%s"></head></html>`, target)
	}))
	defer srv.Close()

	_, err := DiscoverFeed(t.Context(), srv.Client(), srv.URL+"/a")
	if err == nil {
		t.Fatal("expected an error, got nil")
	}
	if got := requests.Load(); got > 2 {
		t.Fatalf("DiscoverFeed made %d requests; want cycle detected after 2", got)
	}
}

func TestDiscoverFeedRelativeLinkAfterRedirect(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/blog":
			http.Redirect(w, r, "/blog/", http.StatusMovedPermanently)
		case "/blog/":
			w.Header().Set("Content-Type", "text/html")
			_, _ = fmt.Fprint(w, `<html><head><link rel="alternate" type="application/rss+xml" href="feed.xml"></head></html>`)
		case "/blog/feed.xml":
			_, _ = fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0"><channel></channel></rss>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	result, err := DiscoverFeed(t.Context(), srv.Client(), srv.URL+"/blog")
	if err != nil {
		t.Fatal(err)
	}
	if want := srv.URL + "/blog/feed.xml"; result.FeedLink != want {
		t.Fatalf("FeedLink = %q; want %q", result.FeedLink, want)
	}
}

func TestRelativeItemLinkAfterFeedMoved(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/feed.xml":
			http.Redirect(w, r, "/blog/feed.xml", http.StatusMovedPermanently)
		case "/blog/feed.xml":
			_, _ = fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0"><channel><item><link>post-1</link></item></channel></rss>`)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()
	want := srv.URL + "/blog/post-1"

	result, err := DiscoverFeed(t.Context(), srv.Client(), srv.URL+"/feed.xml")
	if err != nil {
		t.Fatal(err)
	}
	if got := result.Feed.Items[0].URL; got != want {
		t.Errorf("DiscoverFeed item link = %q; want %q", got, want)
	}

	items, _, err := listItems(t.Context(), srv.Client(), model.Feed{FeedLink: srv.URL + "/feed.xml"}, feedState{})
	if err != nil {
		t.Fatal(err)
	}
	if got := items[0].Link; got != want {
		t.Errorf("listItems item link = %q; want %q", got, want)
	}
}

func TestListItemsSendsSavedStateAfterRedirect(t *testing.T) {
	t.Parallel()

	saved := feedState{ETag: `"abc"`, LastModified: "Wed, 04 Mar 2026 05:06:07 GMT"}
	var got feedState
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/old.xml" {
			http.Redirect(w, r, "/feed.xml", http.StatusMovedPermanently)
			return
		}
		got = feedState{ETag: r.Header.Get("If-None-Match"), LastModified: r.Header.Get("If-Modified-Since")}
		w.WriteHeader(http.StatusNotModified)
	}))
	defer srv.Close()

	if _, _, err := listItems(t.Context(), srv.Client(), model.Feed{FeedLink: srv.URL + "/old.xml"}, saved); err != nil {
		t.Fatal(err)
	}
	if got != saved {
		t.Errorf("server saw %+v; want %+v", got, saved)
	}
}

func TestListItemsRejectsOversizedBody(t *testing.T) {
	t.Parallel()

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/rss+xml")
		_, _ = fmt.Fprint(w, `<?xml version="1.0"?><rss version="2.0"><channel>`)

		chunk := bytes.Repeat([]byte(" "), 32*1024)
		for {
			if _, err := w.Write(chunk); err != nil {
				return
			}
		}
	}))
	defer srv.Close()

	errCh := make(chan error, 1)
	go func() {
		_, _, err := listItems(t.Context(), srv.Client(), model.Feed{FeedLink: srv.URL}, feedState{})
		errCh <- err
	}()

	select {
	case err := <-errCh:
		if _, ok := errors.AsType[*http.MaxBytesError](err); !ok {
			t.Fatalf("listItems error = %v; want *http.MaxBytesError", err)
		}
	// reading up to maxBodySize takes seconds with -race on a slow CI runner
	case <-time.After(time.Minute):
		srv.CloseClientConnections()
		t.Fatal("listItems did not stop reading oversized response")
	}
}
