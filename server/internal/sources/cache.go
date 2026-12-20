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
)

type sourceCache struct {
	mu sync.Mutex

	posts       []model.Post
	lastSuccess time.Time
	nextFetch   time.Time
	lastErr     error

	refreshing chan struct{}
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

		// No cached results yet. Wait for the
		// existing request instead of duplicating it.
		done := c.refreshing

		c.mu.Unlock()

		<-done

		c.mu.Lock()
		defer c.mu.Unlock()

		return c.snapshot(clock())
	}

	// Respect the source's refresh policy.
	if now.Before(c.nextFetch) {

		posts, err := c.snapshot(now)

		c.mu.Unlock()

		return posts, err
	}

	done := make(chan struct{})

	c.refreshing = done

	c.mu.Unlock()

	// Do not hold the mutex during network requests.
	start := time.Now()

	posts, err := src.Fetch()

	devmode.RecordSource(
		src.Name,
		time.Since(start),
		len(posts),
	)

	// A missing response is not a successful empty feed.
	if posts == nil && err == nil {
		err = errors.New("source returned no result")
	}

	finished := clock()

	c.mu.Lock()
	defer c.mu.Unlock()

	c.nextFetch = finished.Add(
		src.Policy.Interval(),
	)

	if err == nil {

		c.posts = slices.Clone(posts)
		c.lastSuccess = finished
		c.lastErr = nil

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

	return c.snapshot(finished)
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
