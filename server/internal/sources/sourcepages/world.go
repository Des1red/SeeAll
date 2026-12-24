package sourcepages

import "SeeAll/internal/model"

func init() {

	registerRSS(model.AudienceDaily, []rssFeed{
		{Name: "Al Jazeera", URL: "https://www.aljazeera.com/xml/rss/all.xml"},
		{Name: "BBC", URL: "https://feeds.bbci.co.uk/news/world/rss.xml"},
		{Name: "Guardian", URL: "https://www.theguardian.com/world/rss"},
		{Name: "Reuters", URL: "https://www.reutersagency.com/feed/?best-topics=world&post_type=best"},
		{Name: "NPR", URL: "https://feeds.npr.org/1001/rss.xml"},
		{Name: "The Atlantic", URL: "https://www.theatlantic.com/feed/all/"},
		{Name: "The New Yorker", URL: "https://www.newyorker.com/feed/everything"},
		{Name: "Slate", URL: "https://slate.com/feeds/all.rss"},
		{Name: "Vox", URL: "https://www.vox.com/rss/index.xml"},
		{Name: "Kottke", URL: "https://feeds.kottke.org/main"},
		{Name: "Longreads", URL: "https://longreads.com/feed/"},
	})
}
