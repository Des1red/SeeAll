package sources

import (
	"sort"
	"sync"
	"time"

	"SeeAll/internal/model"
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

			if err != nil || len(posts) == 0 {
				return
			}

			resultsChan <- posts

		}(s)
	}

	wg.Wait()

	close(resultsChan)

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

func matchesType(sourceType, requestedType string) bool {

	if requestedType != model.AudienceAll {
		return sourceType == requestedType
	}

	switch sourceType {

	case model.AudienceDaily,
		model.AudienceGreece,
		model.AudienceTech,
		model.AudienceSports,
		model.AudienceFinance:

		return true

	default:
		return false
	}
}
