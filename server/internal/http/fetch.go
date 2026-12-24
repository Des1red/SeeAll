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

func Fetch(
	ctx context.Context,
	url string,
	profile RequestProfile,
) ([]byte, error) {

	req, cfg, err := prepareGET(
		ctx,
		url,
		profile,
	)

	if err != nil {
		return nil, err
	}

	limit := cfg.limit

	resp, err := cfg.client.Do(req)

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
