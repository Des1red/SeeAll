package rss

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	feedhttp "SeeAll/internal/http"
)

const testRSS = `
<rss version="2.0">
	<channel>
		<title>Test Feed</title>
		<item>
			<title>First Article</title>
			<link>https://example.com/first</link>
			<guid>first</guid>
			<pubDate>Wed, 23 Dec 2026 12:00:00 GMT</pubDate>
		</item>
		<item>
			<title>Second Article</title>
			<link>https://example.com/second</link>
			<guid>second</guid>
			<pubDate>Wed, 23 Dec 2026 13:00:00 GMT</pubDate>
		</item>
	</channel>
</rss>`

const testAtom = `
<feed xmlns="http://www.w3.org/2005/Atom">
	<title>Test Feed</title>
	<entry>
		<id>first</id>
		<title>First Article</title>
		<link rel="alternate" href="https://example.com/first"/>
		<updated>2026-12-23T12:00:00Z</updated>
	</entry>
</feed>`

func TestParseFeed(t *testing.T) {

	tests := []struct {
		name    string
		data    string
		max     int
		want    int
		wantErr bool
	}{
		{"RSS", testRSS, 10, 2, false},
		{"RSS limited", testRSS, 1, 1, false},
		{"Atom", testAtom, 10, 1, false},
		{"empty RSS", "<rss><channel/></rss>", 10, 0, false},
		{"empty Atom", "<feed/>", 10, 0, false},
		{"invalid XML", "<rss>", 10, 0, true},
		{"unexpected XML", "<html></html>", 10, 0, true},
		{"empty response", "", 10, 0, true},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			posts, err := parseFeed(
				[]byte(tt.data),
				"Test Source",
				tt.max,
			)

			if tt.wantErr {

				if err == nil {
					t.Fatal("expected parsing error")
				}

				return
			}

			if err != nil {
				t.Fatal(err)
			}

			if len(posts) != tt.want {
				t.Fatalf(
					"expected %d posts, got %d",
					tt.want,
					len(posts),
				)
			}
		})
	}
}

func TestFetchRSSProfiles(t *testing.T) {

	tests := []struct {
		name      string
		browser   bool
		userAgent string
	}{
		{
			"standard",
			false,
			feedhttp.UserAgent,
		},
		{
			"browser compatible",
			true,
			"Mozilla/5.0",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			server := httptest.NewServer(
				http.HandlerFunc(
					func(w http.ResponseWriter, r *http.Request) {

						if got := r.Header.Get("User-Agent"); got != tt.userAgent {
							t.Errorf(
								"expected User-Agent %s, got %s",
								tt.userAgent,
								got,
							)
						}

						w.Header().Set(
							"Content-Type",
							"application/rss+xml",
						)

						_, _ = w.Write([]byte(testRSS))
					},
				),
			)

			defer server.Close()

			posts, err := FetchRSS(
				server.URL,
				"Test Source",
				10,
				tt.browser,
			)

			if err != nil {
				t.Fatal(err)
			}

			if len(posts) != 2 {
				t.Fatalf(
					"expected 2 posts, got %d",
					len(posts),
				)
			}
		})
	}
}

func TestFetchRSSStatusError(t *testing.T) {

	server := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				w.Header().Set("Retry-After", "120")
				w.WriteHeader(http.StatusTooManyRequests)
			},
		),
	)

	defer server.Close()

	posts, err := FetchRSS(
		server.URL,
		"Test Source",
		10,
		false,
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

	if posts != nil {
		t.Fatal("expected nil posts")
	}
}
