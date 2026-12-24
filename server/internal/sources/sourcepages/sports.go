package sourcepages

import "SeeAll/internal/model"

func init() {

	registerRSS(model.AudienceSports, []rssFeed{
		{Name: "BBCSport", URL: "https://feeds.bbci.co.uk/sport/rss.xml"},
		{Name: "BBCFootball", URL: "https://feeds.bbci.co.uk/sport/football/rss.xml"},
		{Name: "GuardianSport", URL: "https://www.theguardian.com/sport/rss"},
		{Name: "Gazzetta", URL: "https://www.gazzetta.gr/rss"},
	})
}
