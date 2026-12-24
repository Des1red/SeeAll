package sourcepages

import "SeeAll/internal/model"

func init() {

	registerRSS(model.AudienceTech, []rssFeed{
		{Name: "ArsTechnica", URL: "https://feeds.arstechnica.com/arstechnica/index"},
		{Name: "TechCrunch", URL: "https://techcrunch.com/feed/"},
		{Name: "Krebs", URL: "https://krebsonsecurity.com/feed/"},
		{Name: "DevTo", URL: "https://dev.to/feed"},
		{Name: "HackersNews", URL: "https://feeds.feedburner.com/TheHackersNews"},
		{Name: "TheVerge", URL: "https://www.theverge.com/rss/index.xml"},
		{Name: "Thenewstack", URL: "https://thenewstack.io/feed/"},
		{Name: "Wired", URL: "https://www.wired.com/feed/rss"},
		{Name: "BoingBoing", URL: "https://boingboing.net/feed"},
	})
}
