package sourcepages

import "SeeAll/internal/model"

func init() {

	registerRSS(model.AudienceFinance, []rssFeed{
		{Name: "New Money", URL: "https://www.newmoney.gr/feed/"},
		{Name: "Wall Street Journal Markets", URL: "https://feeds.a.dj.com/rss/RSSMarketsMain.xml"},
		{Name: "Financial Times", URL: "https://www.ft.com/rss/home/international"},
		{Name: "CNBC Finance", URL: "https://search.cnbc.com/rs/search/combinedcms/view.xml?partnerId=wrss01&id=10000664"},
		{Name: "The Economist", URL: "https://www.economist.com/finance-and-economics/rss.xml"},
		{Name: "MarketWatch", URL: "https://feeds.content.dowjones.io/public/rss/mw_topstories"},
	})
}
