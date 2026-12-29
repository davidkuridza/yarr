package client

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
)

const lmodFixture = "Wed, 04 Mar 2026 05:06:07 GMT"

type memoryStateStore struct {
	state  State
	getErr error
	gets   int
}

func (s *memoryStateStore) Get(ctx context.Context) (State, error) {
	s.gets++
	return s.state, s.getErr
}

// roundTrip runs one conditional request and reports the request the next
// round tripper saw.
func roundTrip(t *testing.T, store StateStore, req *http.Request) *http.Request {
	t.Helper()
	var seen *http.Request
	capture := stubRoundTripper(func(r *http.Request) (*http.Response, error) {
		seen = r
		return &http.Response{StatusCode: http.StatusOK, Header: http.Header{}, Body: http.NoBody, Request: r}, nil
	})
	res, err := ConditionalRequests(store, capture).RoundTrip(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if seen == nil {
		t.Fatal("inner round tripper was not reached")
	}
	return seen
}

func TestUserAgentSetsAndOverwritesHeader(t *testing.T) {
	t.Parallel()

	var seen, etag string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("User-Agent")
		etag = r.Header.Get("If-None-Match")
	}))
	defer server.Close()

	client := New("2.0", &memoryStateStore{state: State{ETag: "abc"}})

	get(t, client, server.URL)
	if seen != "Yarr/2.0" {
		t.Errorf("User-Agent = %q; want %q", seen, "Yarr/2.0")
	}
	if etag != "abc" {
		t.Errorf("If-None-Match = %q; want %q", etag, "abc")
	}
}

func TestConditionalRequestsReadsFromStore(t *testing.T) {
	t.Parallel()

	store := &memoryStateStore{state: State{ETag: "abc"}}

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/", nil)
	roundTrip(t, store, req)

	if store.gets != 1 {
		t.Errorf("gets = %d; want 1", store.gets)
	}
}

func TestConditionalRequestsPassesHeaders(t *testing.T) {
	t.Parallel()

	store := &memoryStateStore{state: State{ETag: "abc", LastModified: lmodFixture}}
	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/", nil)
	seen := roundTrip(t, store, req)
	if got := seen.Header.Get("If-None-Match"); got != "abc" {
		t.Errorf("If-None-Match = %q; want %q", got, "abc")
	}
	if got, want := seen.Header.Get("If-Modified-Since"), lmodFixture; got != want {
		t.Errorf("If-Modified-Since = %q; want %q", got, want)
	}
	if req.Header.Get("If-None-Match") != "" || req.Header.Get("If-Modified-Since") != "" {
		t.Error("original request was mutated; want it left unmodified")
	}
}

func TestConditionalRequestsContinuesOnStoreGetError(t *testing.T) {
	t.Parallel()

	store := &memoryStateStore{
		state:  State{ETag: "abc"},
		getErr: errors.New("store unavailable"),
	}

	req, _ := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com/", nil)
	seen := roundTrip(t, store, req)

	if got := seen.Header.Get("If-None-Match"); got != "" {
		t.Errorf("If-None-Match = %q; want empty on a store read failure", got)
	}
}
