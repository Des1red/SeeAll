package rss

import (
	"context"
	"encoding/xml"
	"fmt"

	feedhttp "SeeAll/internal/http"
	"SeeAll/internal/model"
)

func FetchRSS(
	url string,
	source string,
	max int,
	browser bool,
) ([]model.Post, error) {

	profile := feedhttp.ProfileFeed

	if browser {
		profile = feedhttp.ProfileFeedBrowserCompatible
	}

	data, err := feedhttp.Fetch(
		context.Background(),
		url,
		profile,
	)

	if err != nil {
		return nil, err
	}

	return parseFeed(data, source, max)
}

func parseFeed(
	data []byte,
	source string,
	max int,
) ([]model.Post, error) {

	var rss genericRSS

	if err := xml.Unmarshal(data, &rss); err == nil {

		if len(rss.Channel.Items) == 0 {
			return []model.Post{}, nil
		}

		return parseRSS(
			rss.Channel.Items,
			source,
			max,
		), nil
	}

	var atom atomFeed

	if err := xml.Unmarshal(data, &atom); err == nil {

		if len(atom.Entries) == 0 {
			return []model.Post{}, nil
		}

		return parseAtom(
			atom.Entries,
			source,
			max,
		), nil
	}

	return nil, fmt.Errorf("invalid RSS or Atom feed")
}
