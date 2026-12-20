package sourcepages

import (
	"SeeAll/internal/model"
	"SeeAll/internal/sources"
	"SeeAll/internal/sources/rss"
)

func init() {
	sources.RegisterSource(sources.Source{
		Name:   "MetaFilter",
		Type:   model.AudienceGeneral,
		Policy: sources.PolicyModerate,
		Fetch: func() ([]model.Post, error) {
			return rss.FetchRSS(
				"https://www.metafilter.com/rss.xml",
				"MetaFilter",
				50, false,
			)
		},
	})
}
