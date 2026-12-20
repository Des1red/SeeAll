package sourcepages

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"SeeAll/internal/model"
	"SeeAll/internal/sources"
	"SeeAll/internal/sources/img"
	"SeeAll/internal/sources/normalizer"

	feedhttp "SeeAll/internal/http"
)

const (
	HN_TOP         = "https://hacker-news.firebaseio.com/v0/topstories.json"
	HN_ITEM        = "https://hacker-news.firebaseio.com/v0/item/"
	HN_MAX         = 50
	HN_CONCURRENCY = 10

	HN_TIMEOUT = 8 * time.Second
)

var hnClient = &http.Client{
	Timeout: 4 * time.Second,
}

type hnItem struct {
	ID      int    `json:"id"`
	Title   string `json:"title"`
	URL     string `json:"url"`
	Type    string `json:"type"`
	Time    int64  `json:"time"`
	Score   *int   `json:"score"`
	Deleted bool   `json:"deleted"`
	Dead    bool   `json:"dead"`
}

func fetchHNJSON(
	ctx context.Context,
	url string,
	target any,
) error {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		url,
		nil,
	)

	if err != nil {
		return err
	}

	resp, err := hnClient.Do(req)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if err := feedhttp.CheckStatus(resp); err != nil {
		return err
	}

	return json.NewDecoder(
		io.LimitReader(resp.Body, 1<<20),
	).Decode(target)
}

func fetchHN() ([]model.Post, error) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		HN_TIMEOUT,
	)

	defer cancel()

	var ids []int

	if err := fetchHNJSON(ctx, HN_TOP, &ids); err != nil {
		return nil, err
	}

	if len(ids) > HN_MAX {
		ids = ids[:HN_MAX]
	}

	posts := make([]model.Post, 0, len(ids))
	articleURLs := make(map[string]string, len(ids))

	var mu sync.Mutex
	var wg sync.WaitGroup
	var limited *feedhttp.StatusError

	sem := make(chan struct{}, HN_CONCURRENCY)

	for _, id := range ids {

		wg.Add(1)

		go func(id int) {

			defer wg.Done()

			select {
			case sem <- struct{}{}:
			case <-ctx.Done():
				return
			}

			defer func() {
				<-sem
			}()

			var item hnItem

			err := fetchHNJSON(
				ctx,
				HN_ITEM+strconv.Itoa(id)+".json",
				&item,
			)

			if err != nil {

				var statusErr *feedhttp.StatusError

				if errors.As(err, &statusErr) &&
					(statusErr.StatusCode == http.StatusTooManyRequests ||
						statusErr.StatusCode == http.StatusForbidden ||
						!statusErr.RetryAt.IsZero()) {

					mu.Lock()

					if limited == nil {

						copyErr := *statusErr

						limited = &copyErr

					} else {

						if statusErr.RetryAt.After(limited.RetryAt) {
							limited.RetryAt = statusErr.RetryAt
						}

						if statusErr.StatusCode == http.StatusTooManyRequests ||
							statusErr.StatusCode == http.StatusForbidden {

							limited.StatusCode = statusErr.StatusCode
						}
					}

					mu.Unlock()

					// Stop the remaining item requests.
					cancel()
				}

				return
			}

			item.Title = strings.TrimSpace(item.Title)

			if item.ID != id ||
				item.Deleted ||
				item.Dead ||
				item.Type != "story" ||
				item.Title == "" ||
				item.Time <= 0 {
				return
			}

			post := normalizer.NormalizeHN(
				item.ID,
				item.Title,
				"",
				item.Time,
				item.Score,
			)

			mu.Lock()

			posts = append(posts, post)
			articleURLs[post.ID] = item.URL

			mu.Unlock()

		}(id)
	}

	wg.Wait()

	if limited != nil {
		return nil, limited
	}

	if len(posts) == 0 && len(ids) > 0 {

		if err := ctx.Err(); err != nil {
			return nil, err
		}

		return nil, fmt.Errorf(
			"no valid Hacker News stories returned",
		)
	}

	img.EnrichWithOGImagesFrom(
		posts,
		func(post model.Post) string {
			return articleURLs[post.ID]
		},
	)

	return posts, nil
}

func init() {
	sources.RegisterSource(sources.Source{
		Name:   "HackerNews",
		Type:   model.AudienceGeneral,
		Policy: sources.PolicyModerate,
		Fetch:  fetchHN,
	})
}
