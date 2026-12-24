package sourcepages

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	feedhttp "SeeAll/internal/http"
)

func TestFetchHNJSON(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				if r.Method != http.MethodGet {
					t.Errorf("unexpected method: %s", r.Method)
				}

				if r.Header.Get("User-Agent") != feedhttp.UserAgent {
					t.Error("unexpected User-Agent")
				}

				if r.Header.Get("Accept") != "application/json, */*;q=0.1" {
					t.Error("unexpected Accept header")
				}

				w.Header().Set(
					"Content-Type",
					"application/json",
				)

				_, _ = w.Write([]byte(`[123,456,789]`))
			},
		),
	)

	defer server.Close()

	var ids []int

	err := fetchHNJSON(
		context.Background(),
		server.URL,
		&ids,
	)

	if err != nil {
		t.Fatal(err)
	}

	if len(ids) != 3 ||
		ids[0] != 123 ||
		ids[1] != 456 ||
		ids[2] != 789 {

		t.Fatalf("unexpected story IDs: %v", ids)
	}
}

func TestFetchHNJSONInvalidResponse(t *testing.T) {

	tests := []struct {
		name string
		body string
	}{
		{"invalid JSON", `{"id":`},
		{"HTML response", `<html></html>`},
		{"empty response", ""},
		{"trailing data", `[123] invalid`},
		{"wrong JSON type", `{"id":123}`},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {

						_, _ = w.Write([]byte(tt.body))
					},
				),
			)

			defer server.Close()

			var ids []int

			err := fetchHNJSON(
				context.Background(),
				server.URL,
				&ids,
			)

			if err == nil {
				t.Fatal("expected JSON decoding error")
			}
		})
	}
}

func TestFetchHNJSONRateLimited(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				w.Header().Set("Retry-After", "120")
				w.WriteHeader(http.StatusTooManyRequests)
			},
		),
	)

	defer server.Close()

	var ids []int

	err := fetchHNJSON(
		context.Background(),
		server.URL,
		&ids,
	)

	var statusErr *feedhttp.StatusError

	if !errors.As(err, &statusErr) {
		t.Fatalf("expected StatusError, got %v", err)
	}

	if statusErr.StatusCode != http.StatusTooManyRequests {
		t.Fatalf(
			"unexpected status: %d",
			statusErr.StatusCode,
		)
	}

	if statusErr.RetryAt.IsZero() {
		t.Fatal("expected Retry-After timestamp")
	}
}

func TestFetchHNJSONOversized(t *testing.T) {

	body := `"` + strings.Repeat("a", 1<<20) + `"`

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				_, _ = w.Write([]byte(body))
			},
		),
	)

	defer server.Close()

	var result string

	err := fetchHNJSON(
		context.Background(),
		server.URL,
		&result,
	)

	if !errors.Is(err, feedhttp.ErrResponseTooLarge) {
		t.Fatalf(
			"expected response size error, got %v",
			err,
		)
	}
}

func TestFetchHNJSONCancelled(t *testing.T) {

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	var ids []int

	err := fetchHNJSON(
		ctx,
		"https://example.com",
		&ids,
	)

	if !errors.Is(err, context.Canceled) {
		t.Fatalf(
			"expected context cancellation, got %v",
			err,
		)
	}
}
