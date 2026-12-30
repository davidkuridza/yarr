package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestHosts(t *testing.T) {
	t.Parallel()

	handler := Hosts(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}), []string{"Yarr.Example.com:8443", " a.lan", "b.lan.", ""})

	for _, tc := range []struct {
		host    string
		allowed bool
	}{
		{"", true},
		{"localhost", true},
		{"localhost:7070", true},
		{"yarr.localhost", true},
		{"127.0.0.1:7070", true},
		{"192.168.1.5", true},
		{"[::1]", true},
		{"[::1]:7070", true},
		{"yarr.example.com", true},
		{"YARR.example.com.:443", true},
		{"a.lan:7070", true},
		{"b.lan", true},
		{"evil.example", false},
		{"evil.example:7070", false},
		{"127.0.0.1.evil.example", false},
		{"localhost.evil.example", false},
	} {
		req := httptest.NewRequestWithContext(t.Context(), "GET", "/", nil)
		req.Host = tc.host
		rec := httptest.NewRecorder()
		handler.ServeHTTP(rec, req)

		if allowed := rec.Code == http.StatusOK; allowed != tc.allowed {
			t.Errorf("host %q: status = %d; want allowed = %v", tc.host, rec.Code, tc.allowed)
		}
	}
}
