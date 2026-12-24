package http

import (
	"context"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
)

func TestFetchHTMLPrefixBlockedURLs(t *testing.T) {

	urls := []string{
		"http://localhost",
		"http://127.0.0.1",
		"http://10.0.0.1",
		"http://192.168.1.1",
		"http://169.254.169.254",
		"http://[::1]",
		"http://[::ffff:127.0.0.1]",
		"https://example.com:8080",
		"https://user:pass@example.com",
		"file:///etc/passwd",
		"ftp://example.com",
		"://invalid",
	}

	for _, rawURL := range urls {

		t.Run(rawURL, func(t *testing.T) {

			resp, err := FetchHTMLPrefix(
				context.Background(),
				rawURL,
			)

			if err == nil {
				t.Fatal("expected blocked URL error")
			}

			if resp != nil {
				t.Fatal("expected nil response")
			}
		})
	}
}

func TestFetchHTMLPrefixBlocksLocalServer(t *testing.T) {

	var requests atomic.Int32

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				requests.Add(1)

				_, _ = w.Write([]byte("<html></html>"))
			},
		),
	)

	defer server.Close()

	resp, err := FetchHTMLPrefix(
		context.Background(),
		server.URL,
	)

	if err == nil || resp != nil {
		t.Fatal("expected local server to be blocked")
	}

	if requests.Load() != 0 {
		t.Fatal("request reached the local server")
	}
}

func TestExternalClientRedirectValidation(t *testing.T) {

	client := newExternalClient()

	tests := []struct {
		url     string
		allowed bool
	}{
		{"https://example.com/article", true},
		{"http://127.0.0.1", false},
		{"http://169.254.169.254", false},
		{"http://192.168.1.1", false},
		{"https://example.com:8080", false},
	}

	for _, tt := range tests {

		t.Run(tt.url, func(t *testing.T) {

			req, err := http.NewRequest(
				http.MethodGet,
				tt.url,
				nil,
			)

			if err != nil {
				t.Fatal(err)
			}

			err = client.CheckRedirect(
				req,
				nil,
			)

			if (err == nil) != tt.allowed {
				t.Fatalf(
					"unexpected redirect result: %v",
					err,
				)
			}
		})
	}
}

func TestExternalClientRedirectLimit(t *testing.T) {

	client := newExternalClient()

	req, err := http.NewRequest(
		http.MethodGet,
		"https://example.com",
		nil,
	)

	if err != nil {
		t.Fatal(err)
	}

	for count := 1; count <= 4; count++ {

		via := make([]*http.Request, count)

		err := client.CheckRedirect(
			req,
			via,
		)

		if count <= 3 && err != nil {
			t.Fatalf(
				"redirect %d unexpectedly blocked: %v",
				count,
				err,
			)
		}

		if count > 3 && err == nil {
			t.Fatal("redirect limit was not enforced")
		}
	}
}
