package rss

import (
	"encoding/xml"
	"fmt"
	"io"
	"net/http"

	feedhttp "SeeAll/internal/http"
	"SeeAll/internal/model"
)

const maxFeedBytes = 4 << 20

func FetchRSS(
	url string,
	source string,
	max int,
	browser bool,
) ([]model.Post, error) {

	req, err := http.NewRequest(
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return nil, err
	}

	if browser {
		req.Header.Set("User-Agent", "Mozilla/5.0")
	}

	resp, err := httpClient.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if err := feedhttp.CheckStatus(resp); err != nil {
		return nil, err
	}

	data, err := io.ReadAll(
		io.LimitReader(resp.Body, maxFeedBytes+1),
	)

	if err != nil {
		return nil, err
	}

	if len(data) > maxFeedBytes {
		return nil, fmt.Errorf("feed exceeds size limit")
	}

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
