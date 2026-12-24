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

type profileConfig struct {
	client    *http.Client
	limit     int64
	userAgent string
	accept    string
}

func (p RequestProfile) config() (profileConfig, error) {

	switch p {

	case ProfileFeed, ProfileFeedBrowserCompatible:

		agent := UserAgent

		if p == ProfileFeedBrowserCompatible {
			agent = "Mozilla/5.0"
		}

		return profileConfig{
			client:    feedClient,
			limit:     maxFeedBytes,
			userAgent: agent,
			accept:    "application/rss+xml, application/atom+xml, application/xml, text/xml;q=0.9, */*;q=0.1",
		}, nil

	case ProfileJSON:

		return profileConfig{
			client:    jsonClient,
			limit:     maxJSONBytes,
			userAgent: UserAgent,
			accept:    "application/json, */*;q=0.1",
		}, nil

	default:
		return profileConfig{}, fmt.Errorf(
			"unsupported HTTP request profile: %d",
			p,
		)
	}
}

func NewGETRequest(
	ctx context.Context,
	url string,
	profile RequestProfile,
) (*http.Request, error) {

	req, _, err := prepareGET(ctx, url, profile)

	return req, err
}

func prepareGET(
	ctx context.Context,
	url string,
	profile RequestProfile,
) (*http.Request, profileConfig, error) {

	cfg, err := profile.config()

	if err != nil {
		return nil, cfg, err
	}

	req, err := newGET(
		ctx,
		url,
		cfg.userAgent,
		cfg.accept,
	)

	return req, cfg, err
}

func newGET(
	ctx context.Context,
	rawURL, userAgent, accept string,
) (*http.Request, error) {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		rawURL,
		nil,
	)

	if err != nil {
		return nil, err
	}

	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", accept)

	return req, nil
}
