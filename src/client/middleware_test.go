package client

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestUserAgentSetsAndOverwritesHeader(t *testing.T) {
	t.Parallel()

	var seen string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		seen = r.Header.Get("User-Agent")
	}))
	defer server.Close()

	client := New("2.0")

	get(t, client, server.URL)
	if seen != "Yarr/2.0" {
		t.Errorf("User-Agent = %q; want %q", seen, "Yarr/2.0")
	}
}
