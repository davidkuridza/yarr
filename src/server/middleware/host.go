package middleware

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
)

func Hosts(next http.Handler, allowed []string) http.HandlerFunc {
	names := map[string]bool{"": true, "localhost": true}
	for _, name := range allowed {
		names[hostname(name)] = true
	}
	return func(w http.ResponseWriter, r *http.Request) {
		host := hostname(r.Host)
		_, err := netip.ParseAddr(host)
		if err == nil || names[host] || strings.HasSuffix(host, ".localhost") {
			next.ServeHTTP(w, r)
			return
		}
		slog.WarnContext(r.Context(), "rejected unknown host, allow it with -host or YARR_HOSTS", "host", r.Host)
		http.Error(w, fmt.Sprintf("unknown host %q, allow it with -host or YARR_HOSTS", host), http.StatusForbidden)
	}
}

func hostname(hostport string) string {
	name := (&url.URL{Host: strings.TrimSpace(hostport)}).Hostname()
	return strings.TrimSuffix(strings.ToLower(name), ".")
}
