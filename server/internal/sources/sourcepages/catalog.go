package sourcepages

import (
	"SeeAll/internal/model"
	"SeeAll/internal/sources"
)

/* =========================================
   SOURCE REGISTRATION
========================================= */

func init() {
	registerInternational()
	registerGreece()
	registerTechnology()
	registerFinance()
	registerSports()
	registerForums()
}

/* =========================================
   INTERNATIONAL
========================================= */

func registerInternational() {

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

/* =========================================
   GREECE
========================================= */

func registerGreece() {

	registerRSS(model.AudienceGreece, []rssFeed{
		{Name: "ERT News", URL: "https://www.ertnews.gr/feed/"},
		{Name: "Naftemporiki", URL: "https://www.naftemporiki.gr/rss"},
		{Name: "902", URL: "https://www.902.gr/feed/recent", Browser: true},
	})
}

/* =========================================
   TECHNOLOGY
========================================= */

func registerTechnology() {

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

/* =========================================
   FINANCE
========================================= */

func registerFinance() {

	registerRSS(model.AudienceFinance, []rssFeed{
		{Name: "New Money", URL: "https://www.newmoney.gr/feed/"},
		{Name: "Wall Street Journal Markets", URL: "https://feeds.a.dj.com/rss/RSSMarketsMain.xml"},
		{Name: "Financial Times", URL: "https://www.ft.com/rss/home/international"},
		{Name: "CNBC Finance", URL: "https://search.cnbc.com/rs/search/combinedcms/view.xml?partnerId=wrss01&id=10000664"},
		{Name: "The Economist", URL: "https://www.economist.com/finance-and-economics/rss.xml"},
		{Name: "MarketWatch", URL: "https://feeds.content.dowjones.io/public/rss/mw_topstories"},
	})
}

/* =========================================
   SPORTS
========================================= */

func registerSports() {

	registerRSS(model.AudienceSports, []rssFeed{
		{Name: "BBCSport", URL: "https://feeds.bbci.co.uk/sport/rss.xml"},
		{Name: "BBCFootball", URL: "https://feeds.bbci.co.uk/sport/football/rss.xml"},
		{Name: "GuardianSport", URL: "https://www.theguardian.com/sport/rss"},
		{Name: "Gazzetta", URL: "https://www.gazzetta.gr/rss"},
	})
}

/* =========================================
   FORUMS
========================================= */

const (
	HN_TOP  = "https://hacker-news.firebaseio.com/v0/topstories.json"
	HN_ITEM = "https://hacker-news.firebaseio.com/v0/item/"
)

func registerForums() {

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

	sources.RegisterSource(sources.Source{
		Name:   "HackerNews",
		URL:    HN_TOP,
		Type:   model.AudienceGeneral,
		Policy: sources.PolicyModerate,
		Fetch:  fetchHN,
	})
}
