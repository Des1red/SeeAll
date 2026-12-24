package http

import (
	"bytes"
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestProfileConfig(t *testing.T) {

	for _, tt := range []struct {
		profile RequestProfile
		timeout time.Duration
		limit   int64
		agent   string
	}{
		{ProfileFeed, 8 * time.Second, 4 << 20, UserAgent},
		{ProfileFeedBrowserCompatible, 8 * time.Second, 4 << 20, "Mozilla/5.0"},
		{ProfileJSON, 4 * time.Second, 1 << 20, UserAgent},
	} {

		cfg, err := tt.profile.config()

		if err != nil {
			t.Fatal(err)
		}

		again, err := tt.profile.config()

		if err != nil ||
			cfg.client == nil ||
			cfg.client != again.client ||
			cfg.client.Timeout != tt.timeout ||
			cfg.limit != tt.limit ||
			cfg.userAgent != tt.agent {

			t.Fatalf(
				"unexpected config for profile %d: %+v",
				tt.profile,
				cfg,
			)
		}
	}
}

func TestFetchSuccess(t *testing.T) {

	tests := []struct {
		name    string
		profile RequestProfile
		body    string
		accept  string
	}{
		{
			name:    "feed",
			profile: ProfileFeed,
			body:    "<rss></rss>",
			accept:  "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.1",
		},
		{
			name:    "json",
			profile: ProfileJSON,
			body:    `{"id":123}`,
			accept:  "application/json, */*;q=0.1",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {

						if r.Method != http.MethodGet {
							t.Errorf("unexpected method: %s", r.Method)
						}

						if r.Header.Get("User-Agent") != UserAgent {
							t.Error("unexpected User-Agent")
						}

						if r.Header.Get("Accept") != tt.accept {
							t.Error("unexpected Accept header")
						}

						_, _ = w.Write([]byte(tt.body))
					},
				),
			)

			defer server.Close()

			data, err := Fetch(
				context.Background(),
				server.URL,
				tt.profile,
			)

			if err != nil {
				t.Fatal(err)
			}

			if string(data) != tt.body {
				t.Fatalf("unexpected response: %s", data)
			}
		})
	}
}

func TestFetchStatusError(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				w.Header().Set("Retry-After", "120")
				w.WriteHeader(http.StatusTooManyRequests)
			},
		),
	)

	defer server.Close()

	before := time.Now()

	data, err := Fetch(
		context.Background(),
		server.URL,
		ProfileFeed,
	)

	after := time.Now()

	if data != nil {
		t.Fatal("expected nil response")
	}

	var statusErr *StatusError

	if !errors.As(err, &statusErr) {
		t.Fatalf("expected StatusError, got %v", err)
	}

	if statusErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf(
			"unexpected status: %d",
			statusErr.StatusCode,
		)
	}

	if statusErr.RetryAt.Before(
		before.Add(120*time.Second),
	) || statusErr.RetryAt.After(
		after.Add(120*time.Second),
	) {
		t.Fatalf(
			"unexpected retry time: %v",
			statusErr.RetryAt,
		)
	}
}

func TestFetchResponseLimits(t *testing.T) {

	tests := []struct {
		name    string
		profile RequestProfile
		size    int
		wantErr bool
	}{
		{
			"feed exact limit",
			ProfileFeed,
			maxFeedBytes,
			false,
		},
		{
			"feed oversized",
			ProfileFeed,
			maxFeedBytes + 1,
			true,
		},
		{
			"json exact limit",
			ProfileJSON,
			maxJSONBytes,
			false,
		},
		{
			"json oversized",
			ProfileJSON,
			maxJSONBytes + 1,
			true,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			body := bytes.Repeat(
				[]byte("a"),
				tt.size,
			)

			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {

						_, _ = w.Write(body)
					},
				),
			)

			defer server.Close()

			data, err := Fetch(
				context.Background(),
				server.URL,
				tt.profile,
			)

			if tt.wantErr {

				if !errors.Is(err, ErrResponseTooLarge) {
					t.Fatalf(
						"expected response limit error, got %v",
						err,
					)
				}

				if data != nil {
					t.Fatal("expected nil response")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if !bytes.Equal(data, body) {
				t.Fatal("response body mismatch")
			}
		})
	}
}

func TestFetchCancelledContext(t *testing.T) {

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	data, err := Fetch(
		ctx,
		"https://example.com",
		ProfileFeed,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context cancellation, got %v",
			err,
		)
	}

	if data != nil {
		t.Fatal("expected nil response")
	}
}

func TestFetchInvalidProfile(t *testing.T) {

	data, err := Fetch(
		context.Background(),
		"https://example.com",
		RequestProfile(0),
	)

	if err == nil || data != nil {
		t.Fatal("expected invalid profile error")
	}
}

func TestFetchEmptyResponse(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				w.WriteHeader(http.StatusNoContent)
			},
		),
	)

	defer server.Close()

	data, err := Fetch(
		context.Background(),
		server.URL,
		ProfileFeed,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(data) != 0 {
		t.Fatal("expected empty response")
	}
}
