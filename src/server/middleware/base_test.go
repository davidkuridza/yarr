package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestBaseRedirect(t *testing.T) {
	t.Parallel()

	handler := Base(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), "/base")

	req := httptest.NewRequestWithContext(t.Context(), "GET", "/base", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusFound {
		t.Errorf("status = %d; want %d", rec.Code, http.StatusFound)
	}
	if loc := rec.Header().Get("Location"); loc != "/base/" {
		t.Errorf("location = %q; want %q", loc, "/base/")
	}
}

func TestBaseOutsidePath(t *testing.T) {
	t.Parallel()

	called := false
	handler := Base(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		called = true
	}), "/base")

	req := httptest.NewRequestWithContext(t.Context(), "GET", "/other", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("status = %d; want %d", rec.Code, http.StatusNotFound)
	}
	if called {
		t.Error("next handler was called")
	}
}

func TestBaseStripPrefix(t *testing.T) {
	t.Parallel()

	var gotPath string
	handler := Base(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotPath = r.URL.Path
	}), "/base")

	req := httptest.NewRequestWithContext(t.Context(), "GET", "/base/api/status", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if gotPath != "/api/status" {
		t.Errorf("path = %q; want %q", gotPath, "/api/status")
	}
}

func TestBaseEmpty(t *testing.T) {
	t.Parallel()

	handler := Base(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), "")

	req := httptest.NewRequestWithContext(t.Context(), "GET", "/api/status", nil)
	rec := httptest.NewRecorder()
	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d; want %d", rec.Code, http.StatusOK)
	}
}
