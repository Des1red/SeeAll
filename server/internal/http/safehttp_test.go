package http

import (
	"net/netip"
	"net/url"
	"testing"
)

func TestIsPublicIP(t *testing.T) {

	tests := []struct {
		address string
		allowed bool
	}{
		{"8.8.8.8", true},
		{"1.1.1.1", true},
		{"2606:4700:4700::1111", true},

		{"127.0.0.1", false},
		{"10.0.0.1", false},
		{"192.168.1.1", false},
		{"172.16.0.1", false},
		{"169.254.169.254", false},
		{"100.64.0.1", false},
		{"0.0.0.0", false},
		{"::1", false},
		{"fc00::1", false},
		{"fe80::1", false},
		{"::ffff:127.0.0.1", false},
		{"2001:db8::1", false},
	}

	for _, tt := range tests {

		t.Run(tt.address, func(t *testing.T) {

			got := isPublicIP(
				netip.MustParseAddr(tt.address),
			)

			if got != tt.allowed {
				t.Errorf(
					"got %v, want %v",
					got,
					tt.allowed,
				)
			}
		})
	}
}

func TestValidateExternalURL(t *testing.T) {

	tests := []struct {
		raw     string
		allowed bool
	}{
		{"https://example.com/article", true},
		{"http://example.com/article", true},
		{"https://example.com:443", true},

		{"http://localhost", false},
		{"http://127.0.0.1", false},
		{"http://192.168.1.1", false},
		{"http://[::1]", false},
		{"https://example.com:8080", false},
		{"https://user:pass@example.com", false},
		{"ftp://example.com", false},
		{"file:///etc/passwd", false},
	}

	for _, tt := range tests {

		t.Run(tt.raw, func(t *testing.T) {

			u, err := url.Parse(tt.raw)

			if err != nil {
				t.Fatal(err)
			}

			allowed := ValidateExternalURL(u) == nil

			if allowed != tt.allowed {
				t.Errorf(
					"got %v, want %v",
					allowed,
					tt.allowed,
				)
			}
		})
	}
}
