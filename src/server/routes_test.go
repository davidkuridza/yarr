package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/davidkuridza/yarr/src/assets"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

func testServer() *Server {
	db, _ := storage.New(":memory:")

	server := NewServer("127.0.0.1:8000")
	server.StaticFS = assets.StaticFS()
	server.Template = assets.Templates()
	server.Storage = NewLocalStorage(db)

	return server
}

func TestStatic(t *testing.T) {
	t.Parallel()

	handler := testServer().Handler()
	url := "/static/bundle.js"

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", url, nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Result().StatusCode != http.StatusOK {
		t.FailNow()
	}
}

func TestStaticWithBase(t *testing.T) {
	t.Parallel()

	server := testServer()
	server.BasePath = "/sub"

	handler := server.Handler()
	url := "/sub/static/bundle.js"

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", url, nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Result().StatusCode != http.StatusOK {
		t.FailNow()
	}
}

func TestStaticBanTemplates(t *testing.T) {
	t.Parallel()

	server := testServer()
	handler := server.Handler()
	url := "/static/login.html"

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", url, nil)
	handler.ServeHTTP(recorder, request)
	if recorder.Result().StatusCode != http.StatusNotFound {
		t.FailNow()
	}
}

func TestIndexGzipped(t *testing.T) {
	t.Parallel()

	log.SetOutput(io.Discard)
	log.SetOutput(os.Stderr)
	handler := testServer().Handler()
	url := "/"

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", url, nil)
	request.Header.Set("Accept-Encoding", "gzip")
	handler.ServeHTTP(recorder, request)
	response := recorder.Result()
	if response.StatusCode != http.StatusOK {
		t.FailNow()
	}
	if response.Header.Get("Content-Encoding") != "gzip" {
		t.Errorf("invalid content-encoding header: %#v", response.Header.Get("Content-Encoding"))
	}
	if response.Header.Get("Content-Type") != "text/html" {
		t.Errorf("invalid content-type header: %#v", response.Header.Get("Content-Type"))
	}
}

func TestIndexSettingsWhenUnauthenticated(t *testing.T) {
	t.Parallel()

	server := testServer()
	local, ok := server.Storage.(*localStorage)
	if !ok {
		t.Fatalf("Storage is %T; want *localStorage", server.Storage)
	}
	db := local.storage
	db.UpdateSettings(model.UpdateSettingsParams{
		Language:      new("fr"),
		ThemeName:     new("night"),
		RefreshRate:   new(int64(15)),
		FeedListWidth: new(400),
	})
	server.Auth = NewLocalAuthProvider("u", "p", "")

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
	server.Handler().ServeHTTP(recorder, request)
	body := recorder.Body.String()

	if !strings.Contains(body, `"language":"fr"`) {
		t.Error("expected language to be preserved")
	}
	if !strings.Contains(body, `"theme_name":"night"`) {
		t.Error("expected theme_name to be preserved")
	}
	if strings.Contains(body, `"refresh_rate":15`) {
		t.Error("expected refresh_rate to be hidden")
	}
	if strings.Contains(body, `"feed_list_width":400`) {
		t.Error("expected feed_list_width to be hidden")
	}
}

func TestIndexSettingsWhenAuthenticated(t *testing.T) {
	t.Parallel()

	server := testServer()
	local, ok := server.Storage.(*localStorage)
	if !ok {
		t.Fatalf("Storage is %T; want *localStorage", server.Storage)
	}
	db := local.storage
	db.UpdateSettings(model.UpdateSettingsParams{
		Language:      new("fr"),
		ThemeName:     new("night"),
		RefreshRate:   new(int64(15)),
		FeedListWidth: new(400),
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
	server.Handler().ServeHTTP(recorder, request)
	body := recorder.Body.String()

	if !strings.Contains(body, `"refresh_rate":15`) {
		t.Error("expected refresh_rate to be exposed")
	}
	if !strings.Contains(body, `"feed_list_width":400`) {
		t.Error("expected feed_list_width to be exposed")
	}
}

type fakeIngestor struct {
	result AddFeedResult
	err    error
}

func (f fakeIngestor) AddFeed(ctx context.Context, store storage.Storage, feed FeedLink) (AddFeedResult, error) {
	return f.result, f.err
}

func (f fakeIngestor) AddOPML(ctx context.Context, store storage.Storage, file io.Reader) error {
	return f.err
}

func newFeedCreateServer(t *testing.T, ingestor FeedIngestor) http.Handler {
	t.Helper()
	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	server := NewServer("127.0.0.1:8000")
	server.Storage = NewLocalStorage(db)
	server.Ingestor = ingestor
	return server.Handler()
}

func feedCreateRequest(t *testing.T, handler http.Handler) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "POST", "/api/feeds", strings.NewReader(`{"url":"http://example.com"}`))
	request.Header.Set("Content-Type", "application/json")
	handler.ServeHTTP(recorder, request)
	return recorder
}

func TestFeedCreateSuccess(t *testing.T) {
	t.Parallel()

	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	feed := &model.Feed{Id: 1, Title: "RSS Title", FeedLink: "http://example.com/feed"}

	handler := newFeedCreateServer(t, fakeIngestor{result: AddFeedResult{Feed: feed}})
	recorder := feedCreateRequest(t, handler)

	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var resp map[string]any
	if err := json.NewDecoder(recorder.Result().Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "success" {
		t.Fatalf("expected success, got %v", resp["status"])
	}
}

func TestFeedCreateMultiple(t *testing.T) {
	t.Parallel()

	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	choices := []FeedLink{{URL: "http://example.com/rss", Title: "RSS"}}
	handler := newFeedCreateServer(t, fakeIngestor{result: AddFeedResult{Choices: choices}})
	recorder := feedCreateRequest(t, handler)

	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var resp map[string]any
	if err := json.NewDecoder(recorder.Result().Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "multiple" {
		t.Fatalf("expected multiple, got %v", resp["status"])
	}
	if choices, ok := resp["choice"].([]any); !ok || len(choices) != 1 {
		t.Fatalf("expected 1 choice, got %v", resp["choice"])
	}
}

func TestFeedCreateNotFound(t *testing.T) {
	t.Parallel()

	handler := newFeedCreateServer(t, fakeIngestor{})
	recorder := feedCreateRequest(t, handler)

	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var resp map[string]any
	if err := json.NewDecoder(recorder.Result().Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "notfound" {
		t.Fatalf("expected notfound, got %v", resp["status"])
	}
}

func TestFeedCreateError(t *testing.T) {
	t.Parallel()

	log.SetOutput(io.Discard)
	defer log.SetOutput(os.Stderr)

	handler := newFeedCreateServer(t, fakeIngestor{err: errors.New("discovery failed")})
	recorder := feedCreateRequest(t, handler)

	if recorder.Result().StatusCode != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Result().StatusCode)
	}
	var resp map[string]any
	if err := json.NewDecoder(recorder.Result().Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	if resp["status"] != "notfound" {
		t.Fatalf("expected notfound, got %v", resp["status"])
	}
	if len(resp) != 1 {
		t.Fatalf("expected only status field, got %v", resp)
	}
}

// failingStore wraps a real storage and makes every update fail.
type failingStore struct {
	storage.Storage
}

func (failingStore) UpdateFeed(int64, model.UpdateFeedParams) (bool, error) {
	return false, errors.New("db down")
}

func (failingStore) UpdateFolder(int64, model.UpdateFolderParams) (bool, error) {
	return false, errors.New("db down")
}

func TestUpdateFailureReturns500(t *testing.T) {
	t.Parallel()

	log.SetOutput(io.Discard)
	// the parallel subtests run after this function returns, do not defer
	t.Cleanup(func() { log.SetOutput(os.Stderr) })

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	folder := db.CreateFolder("f")
	feed := db.CreateFeed(model.CreateFeedParams{Title: "t", FeedLink: "http://example.com/feed"})

	server := NewServer("127.0.0.1:8000")
	server.Storage = NewLocalStorage(failingStore{db})
	server.Ingestor = fakeIngestor{result: AddFeedResult{Feed: feed}}
	handler := server.Handler()

	tests := []struct{ name, method, path, body string }{
		{"folder update", "PUT", fmt.Sprintf("/api/folders/%d", folder.Id), `{"title":"x"}`},
		{"feed update", "PUT", fmt.Sprintf("/api/feeds/%d", feed.Id), `{"title":"x"}`},
		{"feed create", "POST", "/api/feeds", `{"url":"http://example.com","folder_id":1}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			req := httptest.NewRequestWithContext(t.Context(), tc.method, tc.path, strings.NewReader(tc.body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()
			handler.ServeHTTP(rec, req)
			if rec.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500, got %d", rec.Code)
			}
		})
	}
}

func TestCrossOriginProtection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		path    string
		headers map[string]string
		blocked bool
	}{
		{"cross-site", "/api/folders", map[string]string{"Sec-Fetch-Site": "cross-site"}, true},
		{"same-site", "/api/folders", map[string]string{"Sec-Fetch-Site": "same-site"}, true},
		{"foreign origin", "/api/folders", map[string]string{"Origin": "http://evil.example"}, true},
		{"same-origin", "/api/folders", map[string]string{"Sec-Fetch-Site": "same-origin"}, false},
		{"matching origin", "/api/folders", map[string]string{"Origin": "http://example.com"}, false},
		{"no headers", "/api/folders", nil, false},
		{"under base path", "/sub/api/folders", map[string]string{"Sec-Fetch-Site": "cross-site"}, true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			server := testServer()
			if strings.HasPrefix(test.path, "/sub/") {
				server.BasePath = "/sub"
			}
			req := httptest.NewRequestWithContext(t.Context(), "POST", test.path, strings.NewReader(`{"title":"t"}`))
			for key, value := range test.headers {
				req.Header.Set(key, value)
			}
			rec := httptest.NewRecorder()
			server.Handler().ServeHTTP(rec, req)

			if blocked := rec.Code == http.StatusForbidden; blocked != test.blocked {
				t.Fatalf("status = %d; want blocked = %v", rec.Code, test.blocked)
			}
		})
	}
}
