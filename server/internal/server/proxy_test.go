package server

import (
	"net/http"
	"net/http/httptest"
	"net/netip"
	"testing"
)

func TestExtractIP(t *testing.T) {

	trusted := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/24"),
		netip.MustParsePrefix("2001:db8:1::/48"),
	}

	tests := []struct {
		name      string
		remote    string
		forwarded string
		realIP    string
		want      string
	}{
		{
			name:   "direct IPv4 connection",
			remote: "198.51.100.20:12345",
			want:   "198.51.100.20",
		},
		{
			name:      "untrusted forwarded header",
			remote:    "198.51.100.20:12345",
			forwarded: "203.0.113.99",
			want:      "198.51.100.20",
		},
		{
			name:   "untrusted real IP header",
			remote: "198.51.100.20:12345",
			realIP: "203.0.113.99",
			want:   "198.51.100.20",
		},
		{
			name:      "trusted proxy",
			remote:    "10.0.0.5:12345",
			forwarded: "198.51.100.20",
			want:      "198.51.100.20",
		},
		{
			name:      "multiple trusted proxies",
			remote:    "10.0.0.5:12345",
			forwarded: "198.51.100.20, 10.0.0.8",
			want:      "198.51.100.20",
		},
		{
			name:      "spoofed leftmost address ignored",
			remote:    "10.0.0.5:12345",
			forwarded: "203.0.113.99, 198.51.100.20",
			want:      "198.51.100.20",
		},
		{
			name:   "trusted proxy missing header",
			remote: "10.0.0.5:12345",
			want:   "",
		},
		{
			name:      "malformed forwarding chain",
			remote:    "10.0.0.5:12345",
			forwarded: "198.51.100.20, invalid",
			want:      "",
		},
		{
			name:      "only trusted addresses",
			remote:    "10.0.0.5:12345",
			forwarded: "10.0.0.8, 10.0.0.9",
			want:      "",
		},
		{
			name:   "direct IPv6 connection",
			remote: "[2001:db8:2::10]:12345",
			want:   "2001:db8:2::10",
		},
		{
			name:      "trusted IPv6 proxy",
			remote:    "[2001:db8:1::5]:12345",
			forwarded: "2001:db8:2::10",
			want:      "2001:db8:2::10",
		},
		{
			name:   "mapped IPv4 normalized",
			remote: "[::ffff:198.51.100.20]:12345",
			want:   "198.51.100.20",
		},
		{
			name:   "invalid remote address",
			remote: "invalid",
			want:   "",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(
				http.MethodGet,
				"/news/tech",
				nil,
			)

			req.RemoteAddr = tt.remote

			if tt.forwarded != "" {
				req.Header.Set(
					"X-Forwarded-For",
					tt.forwarded,
				)
			}

			if tt.realIP != "" {
				req.Header.Set(
					"X-Real-IP",
					tt.realIP,
				)
			}

			got := extractIP(req, trusted)

			if got != tt.want {

				t.Fatalf(
					"expected %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}

func TestExtractIPMultipleHeaders(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/news/tech",
		nil,
	)

	req.RemoteAddr = "10.0.0.5:12345"

	req.Header.Add(
		"X-Forwarded-For",
		"203.0.113.99",
	)

	req.Header.Add(
		"X-Forwarded-For",
		"198.51.100.20, 10.0.0.8",
	)

	trusted := []netip.Prefix{
		netip.MustParsePrefix("10.0.0.0/24"),
	}

	got := extractIP(req, trusted)

	if got != "198.51.100.20" {
		t.Fatalf("unexpected client address: %s", got)
	}
}

func TestExtractIPWithoutTrustedProxies(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/news/tech",
		nil,
	)

	req.RemoteAddr = "10.0.0.5:12345"

	req.Header.Set(
		"X-Forwarded-For",
		"198.51.100.20",
	)

	got := extractIP(req, nil)

	if got != "10.0.0.5" {
		t.Fatal("forwarding headers trusted by default")
	}
}
