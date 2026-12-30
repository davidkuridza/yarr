package server

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"

	"github.com/davidkuridza/yarr/src/assets"
	"github.com/davidkuridza/yarr/src/storage"
	"github.com/davidkuridza/yarr/src/storage/model"
)

func testServer() *Server {
	db, _ := storage.New(":memory:")

	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.StaticFS = assets.StaticFS()
	server.Template = assets.Templates()
	server.Storage = db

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

func TestStaticRevalidation(t *testing.T) {
	t.Parallel()

	handler := testServer().Handler()

	for _, encoding := range []string{"", "gzip"} {
		get := func(etag string) (int, http.Header) {
			recorder := httptest.NewRecorder()
			request := httptest.NewRequestWithContext(t.Context(), "GET", "/static/bundle.js", nil)
			request.Header.Set("Accept-Encoding", encoding)
			request.Header.Set("If-None-Match", etag)
			handler.ServeHTTP(recorder, request)
			return recorder.Code, recorder.Header()
		}

		status, header := get("")
		etag := header.Get("ETag")
		if status != http.StatusOK || etag == "" || header.Get("Cache-Control") != "no-cache" {
			t.Fatalf("encoding %q: got %d with headers %v", encoding, status, header)
		}
		if status, _ = get(etag); status != http.StatusNotModified {
			t.Errorf("encoding %q: expected 304, got %d", encoding, status)
		}
	}
}

func TestIndexGzipped(t *testing.T) {
	t.Parallel()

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

func TestIndexSettings(t *testing.T) {
	t.Parallel()

	server := testServer()
	server.Storage.UpdateSettings(model.UpdateSettingsParams{
		Language:      new("fr"),
		ThemeName:     new("night"),
		RefreshRate:   new(int64(15)),
		FeedListWidth: new(400),
	})

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
	server.Handler().ServeHTTP(recorder, request)
	body := recorder.Body.String()

	if !strings.Contains(body, `<html lang="fr" data-theme="night">`) {
		t.Error("expected the page to use the language and theme")
	}
	if !strings.Contains(body, `"refresh_rate":15`) {
		t.Error("expected refresh_rate to be exposed")
	}
	if !strings.Contains(body, `"feed_list_width":400`) {
		t.Error("expected feed_list_width to be exposed")
	}
	if !strings.Contains(body, `<meta name="referrer" content="same-origin">`) {
		t.Error("expected the page to set a referrer policy")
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
	server.Hosts = []string{"example.com"}
	server.Storage = db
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

func TestFeedCreateKeepsFolder(t *testing.T) {
	t.Parallel()

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	folder := db.CreateFolder("f")
	params := model.CreateFeedParams{FeedLink: "http://example.com/feed", FolderID: &folder.Id}
	db.CreateFeed(params)
	params.FolderID = nil

	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = db
	server.Ingestor = fakeIngestor{result: AddFeedResult{Feed: db.CreateFeed(params)}}
	recorder := feedCreateRequest(t, server.Handler())

	var resp struct {
		Feed model.Feed `json:"feed"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]*int64{"response": resp.Feed.FolderId, "stored": db.GetFeed(resp.Feed.Id).FolderId} {
		if got == nil || *got != folder.Id {
			t.Errorf("%s folder = %v; want %d", name, got, folder.Id)
		}
	}

	other := db.CreateFolder("other")
	body := fmt.Sprintf(`{"url":"http://example.com","folder_id":%d}`, other.Id)
	recorder = httptest.NewRecorder()
	server.Handler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), "POST", "/api/feeds", strings.NewReader(body)))
	if err := json.NewDecoder(recorder.Body).Decode(&resp); err != nil {
		t.Fatal(err)
	}
	for name, got := range map[string]*int64{"response": resp.Feed.FolderId, "stored": db.GetFeed(resp.Feed.Id).FolderId} {
		if got == nil || *got != other.Id {
			t.Errorf("sent folder: %s folder = %v; want %d", name, got, other.Id)
		}
	}
}

func TestFeedUpdateLink(t *testing.T) {
	t.Parallel()

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	feed := db.CreateFeed(model.CreateFeedParams{Title: "t", FeedLink: "http://example.com/feed"})
	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = db
	handler := server.Handler()

	for _, tc := range []struct {
		body   string
		status int
		link   string
	}{
		{`{"feed_link":""}`, http.StatusBadRequest, "http://example.com/feed"},
		{`{"feed_link":"  "}`, http.StatusBadRequest, "http://example.com/feed"},
		{`{"feed_link":" http://example.com/new "}`, http.StatusOK, "http://example.com/new"},
	} {
		request := httptest.NewRequestWithContext(t.Context(), "PUT", fmt.Sprintf("/api/feeds/%d", feed.Id), strings.NewReader(tc.body))
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, request)
		if recorder.Code != tc.status {
			t.Errorf("%s: status = %d; want %d", tc.body, recorder.Code, tc.status)
		}
		if got := db.GetFeed(feed.Id).FeedLink; got != tc.link {
			t.Errorf("%s: link = %q; want %q", tc.body, got, tc.link)
		}
	}
}

func TestMarkItemsReadMaxID(t *testing.T) {
	t.Parallel()

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	feed := db.CreateFeed(model.CreateFeedParams{FeedLink: "http://example.com/feed"})
	db.CreateItems([]model.Item{{GUID: "listed", FeedId: feed.Id}})
	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = db
	handler := server.Handler()

	request := func(method, path string) *httptest.ResponseRecorder {
		recorder := httptest.NewRecorder()
		handler.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), method, path, nil))
		return recorder
	}
	unread := func() int {
		status := model.UNREAD
		return len(db.ListItems(model.ItemFilter{Status: &status}, 10, true))
	}

	var list struct {
		MaxID int64 `json:"max_id"`
	}
	if err := json.NewDecoder(request("GET", "/api/items").Body).Decode(&list); err != nil {
		t.Fatal(err)
	}
	db.CreateItems([]model.Item{{GUID: "later", FeedId: feed.Id}})

	if code := request("PUT", "/api/items?max_id=undefined").Code; code != http.StatusBadRequest {
		t.Errorf("bad max_id: status = %d; want 400", code)
	}
	if n := unread(); n != 2 {
		t.Errorf("unread after bad max_id = %d; want 2", n)
	}
	for _, param := range []string{"feed_id", "folder_id"} {
		if code := request("PUT", "/api/items?"+param+"=abc").Code; code != http.StatusBadRequest {
			t.Errorf("bad %s: status = %d; want 400", param, code)
		}
		if n := unread(); n != 2 {
			t.Errorf("unread after bad %s = %d; want 2", param, n)
		}
	}
	request("PUT", fmt.Sprintf("/api/items?max_id=%d", list.MaxID))
	if n := unread(); n != 1 {
		t.Errorf("unread after marking up to max_id = %d; want 1", n)
	}
}

func TestItemCaptionEntities(t *testing.T) {
	t.Parallel()

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	feed := db.CreateFeed(model.CreateFeedParams{FeedLink: "http://example.com/feed"})
	db.CreateItems([]model.Item{{GUID: "1", FeedId: feed.Id, MediaLinks: model.MediaLinks{
		{URL: "http://example.com/a.jpg", Type: "image", Description: "Caf&eacute; &amp; co"},
	}}})
	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = db

	id := db.ListItems(model.ItemFilter{}, 1, true)[0].Id
	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", fmt.Sprintf("/api/items/%d", id), nil)
	server.Handler().ServeHTTP(recorder, request)

	var item model.Item
	if err := json.NewDecoder(recorder.Body).Decode(&item); err != nil {
		t.Fatal(err)
	}
	if got, want := item.MediaLinks[0].Description, "Café & co"; got != want {
		t.Errorf("got caption %q; want %q", got, want)
	}
}

func TestItemListLeavesOutContent(t *testing.T) {
	t.Parallel()

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	feed := db.CreateFeed(model.CreateFeedParams{FeedLink: "http://example.com/feed"})
	db.CreateItems([]model.Item{
		{GUID: "1", FeedId: feed.Id, Title: "titled", Content: "<p>text</p>"},
		{GUID: "2", FeedId: feed.Id, Content: "<p>derived</p>"},
	})
	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = db

	recorder := httptest.NewRecorder()
	request := httptest.NewRequestWithContext(t.Context(), "GET", "/api/items", nil)
	server.Handler().ServeHTTP(recorder, request)

	var body struct {
		List []model.Item `json:"list"`
	}
	if err := json.NewDecoder(recorder.Body).Decode(&body); err != nil {
		t.Fatal(err)
	}
	titles := make([]string, 0, len(body.List))
	for _, item := range body.List {
		titles = append(titles, item.Title)
		if item.Content != "" {
			t.Errorf("item %q has content %q; want none", item.Title, item.Content)
		}
	}
	slices.Sort(titles)
	if want := []string{"derived", "titled"}; !slices.Equal(titles, want) {
		t.Errorf("got titles %v; want %v", titles, want)
	}
}

func TestUnknownHost(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		addr, host string
		status     int
	}{
		{"127.0.0.1:7070", "evil.example", http.StatusForbidden},
		{"myhost.lan:7070", "myhost.lan:7070", http.StatusOK},
		{"unix:/tmp/yarr.sock", "unix", http.StatusForbidden},
	} {
		request := httptest.NewRequestWithContext(t.Context(), "GET", "/manifest.json", nil)
		request.Host = tc.host
		recorder := httptest.NewRecorder()
		NewServer(tc.addr).Handler().ServeHTTP(recorder, request)
		if recorder.Code != tc.status {
			t.Errorf("addr %s, host %s: status = %d; want %d", tc.addr, tc.host, recorder.Code, tc.status)
		}
	}
}

// failingStore wraps a real storage and makes updates and the feed state list fail.
type failingStore struct {
	storage.Storage
}

func (failingStore) UpdateFeed(int64, model.UpdateFeedParams) error {
	return errors.New("db down")
}

func (failingStore) UpdateFolder(int64, model.UpdateFolderParams) error {
	return errors.New("db down")
}

func (failingStore) ListFeedStates() ([]model.FeedState, error) {
	return nil, errors.New("db down")
}

func (failingStore) DeleteFeed(int64) bool { return false }

func (failingStore) DeleteFolder(int64) bool { return false }

func (failingStore) UpdateItem(int64, model.UpdateItemParams) bool { return false }

func (failingStore) MarkItemsRead(model.MarkFilter) bool { return false }

func TestUpdateFailureReturns500(t *testing.T) {
	t.Parallel()

	db, err := storage.New(":memory:")
	if err != nil {
		t.Fatal(err)
	}
	folder := db.CreateFolder("f")
	feed := db.CreateFeed(model.CreateFeedParams{Title: "t", FeedLink: "http://example.com/feed"})

	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = failingStore{db}
	server.Ingestor = fakeIngestor{result: AddFeedResult{Feed: feed}}
	handler := server.Handler()

	tests := []struct{ name, method, path, body string }{
		{"folder update", "PUT", fmt.Sprintf("/api/folders/%d", folder.Id), `{"title":"x"}`},
		{"feed update", "PUT", fmt.Sprintf("/api/feeds/%d", feed.Id), `{"title":"x"}`},
		{"feed create", "POST", "/api/feeds", `{"url":"http://example.com","folder_id":1}`},
		{"folder delete", "DELETE", fmt.Sprintf("/api/folders/%d", folder.Id), ""},
		{"feed delete", "DELETE", fmt.Sprintf("/api/feeds/%d", feed.Id), ""},
		{"item update", "PUT", "/api/items/1", `{"status":"read"}`},
		{"mark read", "PUT", "/api/items", ""},
		{"feed errors", "GET", "/api/feeds/errors", ""},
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

type noFolderStore struct {
	storage.Storage
}

func (noFolderStore) CreateFolder(string) *model.Folder {
	return nil
}

func TestNotStoredReturns500(t *testing.T) {
	t.Parallel()

	db, _ := storage.New(":memory:")
	server := NewServer("127.0.0.1:8000")
	server.Hosts = []string{"example.com"}
	server.Storage = noFolderStore{db}
	server.Ingestor = fakeIngestor{err: fmt.Errorf("add: %w", ErrNotStored)}
	handler := server.Handler()

	var opml bytes.Buffer
	form := multipart.NewWriter(&opml)
	if _, err := form.CreateFormFile("opml", "feeds.opml"); err != nil {
		t.Fatal(err)
	}
	if err := form.Close(); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		url, contentType, body string
	}{
		{"/api/folders", "application/json", `{"title":"a"}`},
		{"/api/feeds", "application/json", `{"url":"http://example.com/feed"}`},
		{"/opml/import", form.FormDataContentType(), opml.String()},
	} {
		recorder := httptest.NewRecorder()
		request := httptest.NewRequestWithContext(t.Context(), "POST", tc.url, strings.NewReader(tc.body))
		request.Header.Set("Content-Type", tc.contentType)
		handler.ServeHTTP(recorder, request)
		if recorder.Code != http.StatusInternalServerError {
			t.Errorf("%s: status = %d; want 500", tc.url, recorder.Code)
		}
	}
}
