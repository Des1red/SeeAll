package http

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"time"
)

var blockedNetworks = []netip.Prefix{
	// IPv4 special-purpose networks.
	netip.MustParsePrefix("0.0.0.0/8"),
	netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"),
	netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"),
	netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"),
	netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"),
	netip.MustParsePrefix("224.0.0.0/4"),
	netip.MustParsePrefix("240.0.0.0/4"),

	// IPv6 special-purpose networks.
	netip.MustParsePrefix("2001::/23"),
	netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"),
	netip.MustParsePrefix("3fff::/20"),
}

var globalIPv6 = netip.MustParsePrefix("2000::/3")

func isPublicIP(ip netip.Addr) bool {

	if !ip.IsValid() || ip.Zone() != "" {
		return false
	}

	ip = ip.Unmap()

	if !ip.IsGlobalUnicast() || ip.IsPrivate() {
		return false
	}

	if ip.Is6() && !globalIPv6.Contains(ip) {
		return false
	}

	for _, network := range blockedNetworks {
		if network.Contains(ip) {
			return false
		}
	}

	return true
}

func ValidateExternalURL(u *url.URL) error {

	if u == nil ||
		u.Hostname() == "" ||
		u.User != nil ||
		u.Opaque != "" {

		return fmt.Errorf("invalid external URL")
	}

	switch u.Scheme {

	case "http":
		if u.Port() != "" && u.Port() != "80" {
			return fmt.Errorf("invalid HTTP port")
		}

	case "https":
		if u.Port() != "" && u.Port() != "443" {
			return fmt.Errorf("invalid HTTPS port")
		}

	default:
		return fmt.Errorf("unsupported URL scheme")
	}

	host := strings.TrimSuffix(
		strings.ToLower(u.Hostname()),
		".",
	)

	if ip, err := netip.ParseAddr(host); err == nil {

		if !isPublicIP(ip) {
			return fmt.Errorf("non-public destination")
		}

		return nil
	}

	if !strings.Contains(host, ".") ||
		strings.HasSuffix(host, ".localhost") ||
		strings.HasSuffix(host, ".local") ||
		strings.HasSuffix(host, ".internal") ||
		strings.HasSuffix(host, ".home.arpa") {

		return fmt.Errorf("invalid external hostname")
	}

	return nil
}

func dialPublic(
	ctx context.Context,
	network string,
	address string,
) (net.Conn, error) {

	host, port, err := net.SplitHostPort(address)

	if err != nil {
		return nil, err
	}

	if port != "80" && port != "443" {
		return nil, fmt.Errorf("blocked destination port")
	}

	var addresses []netip.Addr

	if ip, err := netip.ParseAddr(host); err == nil {

		addresses = []netip.Addr{ip}

	} else {

		addresses, err = net.DefaultResolver.LookupNetIP(
			ctx,
			"ip",
			strings.TrimSuffix(host, ".")+".",
		)

		if err != nil {
			return nil, err
		}
	}

	if len(addresses) == 0 {
		return nil, fmt.Errorf("no destination addresses")
	}

	// Reject the destination if any resolved
	// address is not public.
	for _, ip := range addresses {

		if !isPublicIP(ip) {
			return nil, fmt.Errorf("blocked destination")
		}
	}

	dialer := &net.Dialer{
		Timeout:   2 * time.Second,
		KeepAlive: 30 * time.Second,
	}

	var lastErr error

	// Connect directly to the validated IP, rather
	// than resolving the hostname a second time.
	for _, ip := range addresses {

		conn, err := dialer.DialContext(
			ctx,
			network,
			net.JoinHostPort(ip.Unmap().String(), port),
		)

		if err == nil {
			return conn, nil
		}

		lastErr = err
	}

	return nil, lastErr
}

func newExternalClient() *http.Client {

	return &http.Client{
		Timeout: 3 * time.Second,

		Transport: &http.Transport{
			DialContext:            dialPublic,
			ForceAttemptHTTP2:      true,
			TLSHandshakeTimeout:    2 * time.Second,
			ResponseHeaderTimeout:  2 * time.Second,
			IdleConnTimeout:        60 * time.Second,
			MaxResponseHeaderBytes: 64 << 10,
			MaxIdleConns:           50,
			MaxIdleConnsPerHost:    2,
		},

		CheckRedirect: func(
			req *http.Request,
			via []*http.Request,
		) error {

			if len(via) > 3 {
				return fmt.Errorf("too many redirects")
			}

			return ValidateExternalURL(req.URL)
		},
	}
}
