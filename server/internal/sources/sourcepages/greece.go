package sourcepages

import "SeeAll/internal/model"

func init() {

	registerRSS(model.AudienceGreece, []rssFeed{
		{Name: "ERT News", URL: "https://www.ertnews.gr/feed/"},
		{Name: "Naftemporiki", URL: "https://www.naftemporiki.gr/rss"},
		{Name: "902", URL: "https://www.902.gr/feed/recent", Browser: true},
	})
}
