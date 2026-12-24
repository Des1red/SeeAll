package http

import (
	"fmt"
	"net/http"
	"time"
)

var feedClient = &http.Client{
	Timeout: 8 * time.Second,
}

var jsonClient = &http.Client{
	Timeout: 4 * time.Second,
}

var externalClient = newExternalClient()

func clientForProfile(
	profile RequestProfile,
) (*http.Client, error) {

	switch profile {

	case ProfileFeed, ProfileFeedBrowserCompatible:
		return feedClient, nil

	case ProfileJSON:
		return jsonClient, nil

	default:
		return nil, fmt.Errorf(
			"unsupported HTTP client profile: %d",
			profile,
		)
	}
}
