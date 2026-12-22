package sources

import (
	"errors"
	"log"
	"net/http"
	"slices"
	"sync"
	"time"

	"SeeAll/internal/devmode"
	feedhttp "SeeAll/internal/http"
	"SeeAll/internal/model"
	"SeeAll/internal/sources/img"
)

type sourceCache struct {
	mu sync.Mutex

	posts       []model.Post
	lastSuccess time.Time
	nextFetch   time.Time
	lastErr     error

	refreshing chan struct{}
	generation uint64

	// Used by tests to control image enrichment.
	// Production caches leave this nil.
	enrichPosts func([]model.Post)
}

func (c *sourceCache) hasUsableResult(
	now time.Time,
) bool {

	return !c.lastSuccess.IsZero() &&
		now.Sub(c.lastSuccess) < maxStaleAge
}

// snapshot must be called with the mutex held.
func (c *sourceCache) snapshot(
	now time.Time,
) ([]model.Post, error) {

	if c.hasUsableResult(now) {
		return slices.Clone(c.posts), nil
	}

	return nil, c.lastErr
}

func (c *sourceCache) get(
	src Source,
	clock func() time.Time,
) ([]model.Post, error) {

	c.mu.Lock()

	now := clock()

	// Another request is already refreshing
	// this source.
	if c.refreshing != nil {

		// Serve existing results immediately.
		if c.hasUsableResult(now) {

			posts := slices.Clone(c.posts)

			c.mu.Unlock()

			return posts, nil
		}

		// No usable cache exists yet. Wait for
		// the existing source request.
		done := c.refreshing

		c.mu.Unlock()

		<-done

		c.mu.Lock()
		defer c.mu.Unlock()

		return c.snapshot(clock())
	}

	// Respect the source refresh policy.
	if now.Before(c.nextFetch) {

		posts, err := c.snapshot(now)

		c.mu.Unlock()

		return posts, err
	}

	done := make(chan struct{})

	c.refreshing = done

	// Expired but usable posts are returned
	// while the source refreshes in the background.
	if c.hasUsableResult(now) {

		posts := slices.Clone(c.posts)

		c.mu.Unlock()

		go c.refresh(src, clock, done)

		return posts, nil
	}

	// A cold or excessively old cache must wait
	// for the source, but never for OG images.
	c.mu.Unlock()

	c.refresh(src, clock, done)

	c.mu.Lock()
	defer c.mu.Unlock()

	return c.snapshot(clock())
}

func (c *sourceCache) refresh(
	src Source,
	clock func() time.Time,
	done chan struct{},
) {

	start := time.Now()

	posts, err := src.Fetch()

	duration := time.Since(start)

	// A missing response is not a successful empty feed.
	if posts == nil && err == nil {
		err = errors.New("source returned no result")
	}

	devmode.RecordSource(
		src.Name,
		src.Type,
		duration,
		len(posts),
		err,
	)

	finished := clock()

	var (
		generation    uint64
		postsToEnrich []model.Post
	)

	c.mu.Lock()

	c.nextFetch = finished.Add(
		src.Policy.Interval(),
	)

	if err == nil {

		preserveCachedImages(
			posts,
			c.posts,
		)

		c.posts = slices.Clone(posts)
		c.lastSuccess = finished
		c.lastErr = nil

		c.generation++
		generation = c.generation

		if needsImageEnrichment(c.posts) {
			postsToEnrich = slices.Clone(c.posts)
		}

	} else {

		c.lastErr = err

		c.nextFetch = failureRetryAt(
			finished,
			src.Policy,
			err,
		)

		log.Printf(
			"source %s failed: %v; next fetch: %s",
			src.Name,
			err,
			c.nextFetch.Format(time.RFC3339),
		)
	}

	c.refreshing = nil

	close(done)

	c.mu.Unlock()

	if len(postsToEnrich) > 0 {

		go c.enrichImages(
			generation,
			postsToEnrich,
		)
	}
}

func (c *sourceCache) enrichImages(
	generation uint64,
	posts []model.Post,
) {

	enrich := c.enrichPosts

	if enrich == nil {
		enrich = img.EnrichWithOGImages
	}

	// This mutates only the private clone.
	enrich(posts)

	c.mu.Lock()
	defer c.mu.Unlock()

	// A newer successful source refresh won.
	if c.generation != generation {
		return
	}

	c.posts = slices.Clone(posts)
}

func needsImageEnrichment(
	posts []model.Post,
) bool {

	for _, post := range posts {

		if post.Image == "" &&
			post.ImagePageURL != "" {

			return true
		}
	}

	return false
}

func preserveCachedImages(
	posts []model.Post,
	cached []model.Post,
) {

	images := make(
		map[string]string,
		len(cached),
	)

	for _, post := range cached {

		if post.Image == "" {
			continue
		}

		images[postImageKey(post)] = post.Image
	}

	for i := range posts {

		if posts[i].Image != "" {
			continue
		}

		posts[i].Image = images[postImageKey(posts[i])]
	}
}

func postImageKey(post model.Post) string {

	return post.Source + "\x00" +
		post.ID + "\x00" +
		post.URL
}

func failureRetryAt(
	now time.Time,
	policy FetchPolicy,
	err error,
) time.Time {

	delay := max(
		policy.Interval(),
		minFailureDelay,
	)

	var statusErr *feedhttp.StatusError

	if errors.As(err, &statusErr) {

		switch statusErr.StatusCode {

		case http.StatusTooManyRequests,
			http.StatusForbidden:

			delay = max(delay, rateLimitDelay)
		}

		next := now.Add(delay)

		if statusErr.RetryAt.After(next) {
			return statusErr.RetryAt
		}

		return next
	}

	return now.Add(delay)
}
