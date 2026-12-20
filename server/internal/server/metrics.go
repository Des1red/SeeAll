package server

import (
	"crypto/sha256"
	"encoding/hex"
	"net"
	"net/http"
	"net/netip"
	"strings"
	"time"

	"SeeAll/internal/metrics"
	"SeeAll/internal/model"
)

func metricsMiddleware(
	runtime model.Runtime,
	next http.Handler,
) http.Handler {

	return http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		if !shouldRecordMetrics(r) {

			next.ServeHTTP(w, r)

			return
		}
		metrics.IncActive()
		defer metrics.DecActive()

		metrics.RecordRequest(
			metricsEndpoint(r.URL.Path),
			"",
			time.Now(),
		)
		next.ServeHTTP(w, r)
	})
}

func shouldRecordMetrics(r *http.Request) bool {

	path := r.URL.Path

	if strings.HasPrefix(path, "/admin") ||
		strings.HasPrefix(path, "/config") ||
		strings.HasPrefix(path, "/ping") ||
		strings.HasPrefix(path, "/analytics/") {

		return false
	}

	if r.Method == http.MethodOptions ||
		path == "/favicon.ico" ||
		path == "/" {

		return false
	}

	for _, suffix := range []string{
		".html",
		".css",
		".js",
		".png",
		".json",
	} {

		if strings.HasSuffix(path, suffix) {
			return false
		}
	}

	return true
}

func metricsEndpoint(path string) string {

	switch path {

	case "/news/" + model.AudienceAll,
		"/news/" + model.AudienceDaily,
		"/news/" + model.AudienceGeneral,
		"/news/" + model.AudienceGreece,
		"/news/" + model.AudienceTech,
		"/news/" + model.AudienceSports,
		"/news/" + model.AudienceFinance:

		return path

	default:
		return "other"
	}
}
func parseIPAddress(value string) (netip.Addr, bool) {

	value = strings.TrimSpace(value)

	if host, _, err := net.SplitHostPort(value); err == nil {

		value = host
	}

	addr, err := netip.ParseAddr(value)

	if err != nil {
		return netip.Addr{}, false
	}

	if addr.Zone() != "" {
		addr = addr.WithZone("")
	}

	return addr.Unmap(), true
}

func isTrustedProxy(
	addr netip.Addr,
	trusted []netip.Prefix,
) bool {

	for _, prefix := range trusted {

		if prefix.Contains(addr) {
			return true
		}
	}

	return false
}

func extractIP(
	r *http.Request,
	trusted []netip.Prefix,
) string {

	peer, ok := parseIPAddress(
		r.RemoteAddr,
	)

	if !ok {
		return ""
	}

	// An untrusted peer cannot provide
	// authoritative forwarding headers.
	if !isTrustedProxy(peer, trusted) {

		return peer.String()
	}

	headers := r.Header.Values(
		"X-Forwarded-For",
	)

	if len(headers) == 0 {
		return ""
	}

	chain := strings.Split(
		strings.Join(headers, ","),
		",",
	)

	// Traverse from the immediate proxy towards
	// the originating client.
	for i := len(chain) - 1; i >= 0; i-- {

		addr, ok := parseIPAddress(chain[i])

		if !ok {
			return ""
		}

		if !isTrustedProxy(addr, trusted) {

			return addr.String()
		}
	}

	// No identifiable untrusted client.
	return ""
}

func hashIP(ip string, hash string) string {
	h := sha256.Sum256([]byte(ip + hash))
	return hex.EncodeToString(h[:])
}
