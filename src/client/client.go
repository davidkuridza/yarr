package client

import (
	"net"
	"net/http"
	"time"
)

const (
	userAgentPrefix = "Yarr/"

	requestTimeout        = 120 * time.Second
	dialTimeout           = 10 * time.Second
	tlsHandshakeTimeout   = 10 * time.Second
	expectContinueTimeout = time.Second
	idleConnTimeout       = 90 * time.Second
	maxIdleConns          = 64
	maxIdleConnsPerHost   = 1
)

func New(version string, state StateStore) *http.Client {
	return &http.Client{
		Timeout:   requestTimeout,
		Transport: UserAgent(userAgentPrefix+version, ConditionalRequests(state, newTransport())),
	}
}

func newTransport() *http.Transport {
	return &http.Transport{
		Proxy:                 http.ProxyFromEnvironment,
		DialContext:           (&net.Dialer{Timeout: dialTimeout}).DialContext,
		ForceAttemptHTTP2:     true,
		MaxIdleConns:          maxIdleConns,
		MaxIdleConnsPerHost:   maxIdleConnsPerHost,
		IdleConnTimeout:       idleConnTimeout,
		TLSHandshakeTimeout:   tlsHandshakeTimeout,
		ExpectContinueTimeout: expectContinueTimeout,
	}
}
