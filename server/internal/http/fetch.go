package http

import (
	"context"
	"errors"
	"fmt"
	"io"
)

const (
	maxFeedBytes = 4 << 20
	maxJSONBytes = 1 << 20
)

var ErrResponseTooLarge = errors.New(
	"HTTP response exceeds size limit",
)

func responseLimit(
	profile RequestProfile,
) (int64, error) {

	switch profile {

	case ProfileFeed, ProfileFeedBrowserCompatible:
		return maxFeedBytes, nil

	case ProfileJSON:
		return maxJSONBytes, nil

	default:
		return 0, fmt.Errorf(
			"unsupported HTTP response profile: %d",
			profile,
		)
	}
}

func Fetch(
	ctx context.Context,
	url string,
	profile RequestProfile,
) ([]byte, error) {

	req, err := NewGETRequest(
		ctx,
		url,
		profile,
	)

	if err != nil {
		return nil, err
	}

	client, err := clientForProfile(profile)

	if err != nil {
		return nil, err
	}

	limit, err := responseLimit(profile)

	if err != nil {
		return nil, err
	}

	resp, err := client.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if err := CheckStatus(resp); err != nil {
		return nil, err
	}

	data, err := io.ReadAll(
		io.LimitReader(resp.Body, limit+1),
	)

	if err != nil {
		return nil, err
	}

	if int64(len(data)) > limit {
		return nil, fmt.Errorf(
			"%w: maximum %d bytes",
			ErrResponseTooLarge,
			limit,
		)
	}

	return data, nil
}
