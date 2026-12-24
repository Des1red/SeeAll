package sourcepages

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRSSFeedFetch(t *testing.T) {

	srv := httptest.NewServer(
		http.HandlerFunc(
			func(w http.ResponseWriter, r *http.Request) {

				if r.UserAgent() != "Mozilla/5.0" {
					t.Errorf(
						"wrong profile: %s",
						r.UserAgent(),
					)
				}

				item := "<item><title>A</title>" +
					"<link>https://example.com/a</link></item>"

				io.WriteString(
					w,
					"<rss><channel>"+
						strings.Repeat(item, 51)+
						"</channel></rss>",
				)
			},
		),
	)

	defer srv.Close()

	f := rssFeed{
		Name:    "Test",
		URL:     srv.URL,
		Browser: true,
	}

	posts, err := f.fetch()

	if err != nil ||
		len(posts) != 50 ||
		posts[0].Source != f.Name {

		t.Fatalf(
			"got %d posts, error %v",
			len(posts),
			err,
		)
	}
}
