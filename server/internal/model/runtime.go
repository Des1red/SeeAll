package model

import "net/netip"

type Runtime struct {
	Dev        bool
	APIDev     string
	APIProd    string
	DevOrigin  string
	ProdOrigin string
	Port       string

	// Credentials.
	User      string
	Pass      string
	JWTsecret string
	HashSalt  string

	TrustedProxyCIDRs []netip.Prefix
}
