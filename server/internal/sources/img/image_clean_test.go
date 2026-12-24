package img

import (
	"net/url"
	"testing"

	feedhttp "SeeAll/internal/http"
)

func TestImageURLs(t *testing.T) {

	base, err := url.Parse(
		"https://news.example/story/1",
	)

	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		raw  string
		want string
	}{
		{
			"//upload.wikimedia.org/a.jpg?x=1&amp;y=2",
			"https://upload.wikimedia.org/a.jpg?x=1&y=2",
		},
		{"https://ad.example/a.jpg", ""},
		{"https://cdn.example/PIXEL.png", ""},
		{"https://cdn.example/a.GIF?v=1", ""},
		{"https://127.0.0.1/a.jpg", ""},
		{"https://user@example.com/a.jpg", ""},
		{"javascript:alert(1)", ""},
	}

	for _, tt := range tests {

		if got := CleanImageURL(tt.raw); got != tt.want {

			t.Errorf(
				"feed %q: got %q, want %q",
				tt.raw,
				got,
				tt.want,
			)
		}

		resp := &feedhttp.HTMLResponse{
			FinalURL: base,
			Body: []byte(
				`<meta property="og:image" content="` +
					tt.raw + `">`,
			),
		}

		if got := extractOGImage(resp); got != tt.want {

			t.Errorf(
				"OG %q: got %q, want %q",
				tt.raw,
				got,
				tt.want,
			)
		}
	}

	if CleanImageURL("/cover.jpg") != "" ||
		resolveImageURL("/cover.jpg", base) !=
			"https://news.example/cover.jpg" {

		t.Fatal("relative images need an article URL")
	}
}
