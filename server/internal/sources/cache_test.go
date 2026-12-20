package sources

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	feedhttp "SeeAll/internal/http"
	"SeeAll/internal/model"
)

func TestSourceCachePolicy(t *testing.T) {

	now := time.Now()
	calls := 0

	cache := &sourceCache{}

	src := Source{
		Name:   "Test",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {
			calls++

			return []model.Post{
				{ID: "1"},
			}, nil
		},
	}

	clock := func() time.Time {
		return now
	}

	cache.get(src, clock)

	now = now.Add(time.Minute)

	cache.get(src, clock)

	if calls != 1 {
		t.Fatalf("expected 1 fetch, got %d", calls)
	}

	now = now.Add(time.Minute)

	cache.get(src, clock)

	if calls != 2 {
		t.Fatalf("expected 2 fetches, got %d", calls)
	}
}

func TestSourceCacheStaleRecovery(t *testing.T) {

	now := time.Now()
	calls := 0

	cache := &sourceCache{}

	src := Source{
		Name:   "Test",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {
			calls++

			if calls > 1 {
				return nil, errors.New("network failure")
			}

			return []model.Post{
				{ID: "original"},
			}, nil
		},
	}

	clock := func() time.Time {
		return now
	}

	cache.get(src, clock)

	now = now.Add(2 * time.Minute)

	posts, err := cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 || posts[0].ID != "original" {
		t.Fatal("cached posts were not preserved")
	}
}

func TestSourceCacheConcurrentRequests(t *testing.T) {

	var calls atomic.Int32
	var wg sync.WaitGroup

	cache := &sourceCache{}

	started := make(chan struct{})
	release := make(chan struct{})

	src := Source{
		Name:   "Test",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {

			if calls.Add(1) == 1 {
				close(started)
			}

			<-release

			return []model.Post{
				{ID: "1"},
			}, nil
		},
	}

	for i := 0; i < 20; i++ {

		wg.Add(1)

		go func() {

			defer wg.Done()

			posts, err := cache.get(src, time.Now)

			if err != nil || len(posts) != 1 {
				t.Error("unexpected cache result")
			}

		}()
	}

	<-started

	close(release)

	wg.Wait()

	if calls.Load() != 1 {

		t.Fatalf(
			"expected one upstream fetch, got %d",
			calls.Load(),
		)
	}
}

func TestSourceCacheRetryAfter(t *testing.T) {

	now := time.Now()

	err := &feedhttp.StatusError{
		StatusCode: 429,
		RetryAt:    now.Add(40 * time.Minute),
	}

	next := failureRetryAt(
		now,
		PolicyStandard,
		err,
	)

	if !next.Equal(err.RetryAt) {
		t.Fatal("Retry-After was not respected")
	}
}

func TestSourceCacheRateLimitCooldown(t *testing.T) {

	now := time.Now()

	err := &feedhttp.StatusError{
		StatusCode: 429,
	}

	next := failureRetryAt(
		now,
		PolicyFlexible,
		err,
	)

	if next.Sub(now) != 15*time.Minute {
		t.Fatal("incorrect rate limit cooldown")
	}
}
