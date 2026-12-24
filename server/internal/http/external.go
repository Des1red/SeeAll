package http

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
)

const maxHTMLPrefixBytes = 64 << 10

type HTMLResponse struct {
	Body     []byte
	FinalURL *url.URL
}

func FetchHTMLPrefix(
	ctx context.Context,
	rawURL string,
) (*HTMLResponse, error) {

	const accept = "text/html, application/xhtml+xml;q=0.9, */*;q=0.1"

	req, err := newGET(
		ctx,
		rawURL,
		UserAgent,
		accept,
	)

	if err != nil {
		return nil, err
	}

	if err := ValidateExternalURL(req.URL); err != nil {
		return nil, err
	}

	resp, err := externalClient.Do(req)

	if err != nil {
		return nil, err
	}

	defer resp.Body.Close()

	if err := CheckStatus(resp); err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf(
			"unexpected HTML response status: %d",
			resp.StatusCode,
		)
	}

	body, err := io.ReadAll(
		io.LimitReader(
			resp.Body,
			maxHTMLPrefixBytes,
		),
	)

	if err != nil {
		return nil, err
	}

	return &HTMLResponse{
		Body:     body,
		FinalURL: resp.Request.URL,
	}, nil
}
