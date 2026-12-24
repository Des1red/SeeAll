package sources

import (
	"errors"
	"sort"
	"sync"
	"time"

	"SeeAll/internal/model"
)

var ErrAllSourcesFailed = errors.New(
	"all matching sources failed",
)

func FetchByType(t string) ([]model.Post, error) {

	var filtered []Source

	for _, s := range GetSources() {
		if matchesType(s.Type, t) {
			filtered = append(filtered, s)
		}
	}

	var wg sync.WaitGroup

	resultsChan := make(
		chan []model.Post,
		len(filtered),
	)

	for _, s := range filtered {

		wg.Add(1)

		go func(src Source) {

			defer wg.Done()

			posts, err := src.cache.get(
				src,
				time.Now,
			)

			if err != nil {
				return
			}

			resultsChan <- posts

		}(s)
	}

	wg.Wait()

	close(resultsChan)

	// All senders are done.
	// A successful empty feed also sends a result.
	if len(filtered) > 0 && len(resultsChan) == 0 {
		return nil, ErrAllSourcesFailed
	}

	var results []model.Post

	for posts := range resultsChan {
		results = append(results, posts...)
	}

	sort.Slice(results, func(i, j int) bool {
		return results[i].Time > results[j].Time
	})

	seen := make(map[string]bool)

	dedup := make([]model.Post, 0, len(results))

	for _, p := range results {

		if seen[p.URL] {
			continue
		}

		seen[p.URL] = true

		dedup = append(dedup, p)
	}

	return dedup, nil
}

func matchesType(
	sourceType,
	requestedType string,
) bool {

	if requestedType != model.AudienceAll {
		return sourceType == requestedType
	}

	return model.AudienceIncludedInAll(
		sourceType,
	)
}
