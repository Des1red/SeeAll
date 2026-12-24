package sourcepages

import (
	"SeeAll/internal/model"
	"SeeAll/internal/sources"
)

func init() {

	registerRSS(model.AudienceGeneral, []rssFeed{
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
	})
}
