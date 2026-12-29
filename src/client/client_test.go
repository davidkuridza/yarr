package client

import (
	"io"
	"net/http"
	"testing"
	"time"
)

type stubRoundTripper func(*http.Request) (*http.Response, error)

func (f stubRoundTripper) RoundTrip(req *http.Request) (*http.Response, error) {
	return f(req)
}

func get(t *testing.T, client *http.Client, url string) {
	t.Helper()
	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, url, nil)
	if err != nil {
		t.Fatal(err)
	}
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := io.Copy(io.Discard, res.Body); err != nil {
		t.Fatal(err)
	}
	if err := res.Body.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestDefaults(t *testing.T) {
	t.Parallel()

	if got := New("", &memoryStateStore{}).Timeout; got != 120*time.Second {
		t.Errorf("Timeout = %v; want 2m0s", got)
	}

	transport := newTransport()
	if transport.MaxIdleConns != 64 {
		t.Errorf("MaxIdleConns = %d; want 64", transport.MaxIdleConns)
	}
	if transport.MaxIdleConnsPerHost != 1 {
		t.Errorf("MaxIdleConnsPerHost = %d; want 1", transport.MaxIdleConnsPerHost)
	}
	if transport.MaxConnsPerHost != 0 {
		t.Errorf("MaxConnsPerHost = %d; want 0", transport.MaxConnsPerHost)
	}
	if transport.IdleConnTimeout != 90*time.Second {
		t.Errorf("IdleConnTimeout = %v; want 1m30s", transport.IdleConnTimeout)
	}
	if transport.DisableKeepAlives {
		t.Error("DisableKeepAlives = true; want false")
	}
	if !transport.ForceAttemptHTTP2 {
		t.Error("ForceAttemptHTTP2 = false; want true")
	}
	if transport.Proxy == nil {
		t.Error("Proxy = nil; want non-nil")
	}
	if transport.TLSHandshakeTimeout != 10*time.Second {
		t.Errorf("TLSHandshakeTimeout = %v; want 10s", transport.TLSHandshakeTimeout)
	}
	if transport.ResponseHeaderTimeout != 0 {
		t.Errorf("ResponseHeaderTimeout = %v; want 0", transport.ResponseHeaderTimeout)
	}
	if transport.ExpectContinueTimeout != time.Second {
		t.Errorf("ExpectContinueTimeout = %v; want 1s", transport.ExpectContinueTimeout)
	}
	if transport.DialContext == nil {
		t.Error("DialContext = nil; want a dialer carrying the dial timeout")
	}
}
