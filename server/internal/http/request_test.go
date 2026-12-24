package http

import (
	"context"
	"errors"
	"net/http"
	"testing"
)

func TestNewGETRequest(t *testing.T) {

	tests := []struct {
		name    string
		profile RequestProfile
		accept  string
	}{
		{
			name:    "feed",
			profile: ProfileFeed,
			accept:  "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.1",
		},
		{
			name:    "json",
			profile: ProfileJSON,
			accept:  "application/json, */*;q=0.1",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			const url = "https://example.com/feed"

			ctx, cancel := context.WithCancel(
				context.Background(),
			)

			defer cancel()

			req, err := NewGETRequest(
				ctx,
				url,
				tt.profile,
			)

			if err != nil {
				t.Fatal(err)
			}

			if req.Method != http.MethodGet {
				t.Fatalf("unexpected method: %s", req.Method)
			}

			if req.URL.String() != url {
				t.Fatalf("unexpected URL: %s", req.URL)
			}

			if got := req.Header.Get("User-Agent"); got != UserAgent {
				t.Fatalf("unexpected User-Agent: %s", got)
			}

			if got := req.Header.Get("Accept"); got != tt.accept {
				t.Fatalf("unexpected Accept: %s", got)
			}

			cancel()

			if !errors.Is(
				req.Context().Err(),
				context.Canceled,
			) {
				t.Fatal("request context was not cancelled")
			}
		})
	}
}

func TestNewGETRequestInvalidProfile(t *testing.T) {

	for _, profile := range []RequestProfile{0, 255} {

		req, err := NewGETRequest(
			context.Background(),
			"https://example.com",
			profile,
		)

		if err == nil || req != nil {
			t.Fatalf("expected invalid profile error: %d", profile)
		}
	}
}

func TestNewGETRequestInvalidURL(t *testing.T) {

	req, err := NewGETRequest(
		context.Background(),
		"://invalid",
		ProfileFeed,
	)

	if err == nil || req != nil {
		t.Fatal("expected invalid URL error")
	}
}

func TestNewGETRequestNilContext(t *testing.T) {

	req, err := NewGETRequest(
		nil,
		"https://example.com",
		ProfileFeed,
	)

	if err == nil || req != nil {
		t.Fatal("expected nil context error")
	}
}
