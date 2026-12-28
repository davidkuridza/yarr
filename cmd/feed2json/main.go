package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"github.com/davidkuridza/yarr/src/parser"
)

func main() {
	if len(os.Args) != 2 {
		_, _ = fmt.Fprintln(os.Stdout, "usage: <script> [url|filepath]")
		return
	}
	url := os.Args[1]
	var r io.Reader

	if strings.HasPrefix(url, "http") {
		req, err := http.NewRequestWithContext(context.Background(), http.MethodGet, url, nil) //nolint:gosec
		if err != nil {
			log.Fatalf("failed to get url %s: %s", url, err) //nolint:gosec
		}
		res, err := http.DefaultClient.Do(req) //nolint:gosec
		if err != nil {
			log.Fatalf("failed to get url %s: %s", url, err) //nolint:gosec
		}
		defer func() { _ = res.Body.Close() }()
		r = res.Body
	} else {
		var err error
		r, err = os.Open(url) //nolint:gosec
		if err != nil {
			log.Fatalf("failed to open file: %s", err)
		}
	}
	feed, err := parser.Parse(r)
	if err != nil {
		log.Fatalf("failed to parse feed: %s", err) //nolint:gocritic
	}
	body, err := json.MarshalIndent(feed, "", "  ")
	if err != nil {
		log.Fatalf("failed to marshall feed: %s", err)
	}
	_, _ = fmt.Fprintln(os.Stdout, string(body))
}
