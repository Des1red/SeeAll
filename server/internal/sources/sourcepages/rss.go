package sourcepages

import (
	"SeeAll/internal/model"
	"SeeAll/internal/sources"
	"SeeAll/internal/sources/rss"
)

const rssPostLimit = 50

type rssFeed struct {
	Name    string
	URL     string
	Policy  sources.FetchPolicy
	Browser bool
}

func (f rssFeed) fetch() ([]model.Post, error) {

	return rss.FetchRSS(
		f.URL,
		f.Name,
		rssPostLimit,
		f.Browser,
	)
}

func registerRSS(category string, feeds []rssFeed) {

	for _, f := range feeds {

		sources.RegisterSource(sources.Source{
			Name:   f.Name,
			URL:    f.URL,
			Type:   category,
			Policy: f.Policy,
			Fetch:  f.fetch,
		})
	}
}
