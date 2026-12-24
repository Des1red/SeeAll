package http

import (
	"context"
	"fmt"
	"net/http"
)

type RequestProfile uint8

const (
	ProfileFeed RequestProfile = iota + 1
	ProfileJSON
	ProfileFeedBrowserCompatible
)

const UserAgent = "SeeAll/1.0 (+https://github.com/Des1red/SeeAll)"

func NewGETRequest(
	ctx context.Context,
	url string,
	profile RequestProfile,
) (*http.Request, error) {

	var accept string

	switch profile {

	case ProfileFeed, ProfileFeedBrowserCompatible:
		accept = "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.1"

	case ProfileJSON:
		accept = "application/json, */*;q=0.1"

	default:
		return nil, fmt.Errorf(
			"unsupported HTTP request profile: %d",
			profile,
		)
	}

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return nil, err
	}

	userAgent := UserAgent

	if profile == ProfileFeedBrowserCompatible {
		userAgent = "Mozilla/5.0"
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)

	return req, nil
}
