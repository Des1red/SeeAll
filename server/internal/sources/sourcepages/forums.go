package sourcepages

import (
	"SeeAll/internal/model"
	"SeeAll/internal/sources"
	"SeeAll/internal/sources/rss"
)

func init() {

	forums := []struct {
		Name   string
		URL    string
		Policy sources.FetchPolicy
	}{
		{
			Name:   "MetaFilter",
			URL:    "https://rss.metafilter.com/metafilter.rss",
			Policy: sources.PolicyModerate,
		},
		{
			Name:   "Ask MetaFilter",
			URL:    "https://rss.metafilter.com/ask.rss",
			Policy: sources.PolicyModerate,
		},
		{
			Name:   "Lobsters",
			URL:    "https://lobste.rs/rss",
			Policy: sources.PolicyModerate,
		},
		{
			Name:   "Tildes",
			URL:    "https://tildes.net/topics.rss",
			Policy: sources.PolicyModerate,
		},
		{
			Name:   "Lemmy World News",
			URL:    "https://lemmy.world/feeds/c/world.xml?sort=Hot",
			Policy: sources.PolicyModerate,
		},
		{
			Name:   "Ask Lemmy",
			URL:    "https://lemmy.world/feeds/c/asklemmy.xml?sort=Hot",
			Policy: sources.PolicyModerate,
		},
	}

	for _, forum := range forums {

		sources.RegisterSource(sources.Source{
			Name:   forum.Name,
			Type:   model.AudienceGeneral,
			Policy: forum.Policy,

			Fetch: func() ([]model.Post, error) {
				return rss.FetchRSS(
					forum.URL,
					forum.Name,
					50,
					false,
				)
			},
		})
	}
}
