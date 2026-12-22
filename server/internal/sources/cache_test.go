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

func waitForCacheRefresh(
	t *testing.T,
	cache *sourceCache,
) {

	t.Helper()

	cache.mu.Lock()
	done := cache.refreshing
	cache.mu.Unlock()

	if done == nil {
		return
	}

	select {

	case <-done:

	case <-time.After(2 * time.Second):
		t.Fatal("cache refresh did not finish")
	}
}

func TestSourceCachePolicy(t *testing.T) {

	now := time.Now()

	var calls atomic.Int32

	cache := &sourceCache{}

	src := Source{
		Name:   "Test",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {

			calls.Add(1)

			return []model.Post{
				{ID: "1"},
			}, nil
		},
	}

	clock := func() time.Time {
		return now
	}

	_, err := cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(time.Minute)

	_, err = cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	if calls.Load() != 1 {
		t.Fatalf(
			"expected 1 fetch, got %d",
			calls.Load(),
		)
	}

	now = now.Add(time.Minute)

	_, err = cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	waitForCacheRefresh(t, cache)

	if calls.Load() != 2 {
		t.Fatalf(
			"expected 2 fetches, got %d",
			calls.Load(),
		)
	}
}

func TestSourceCacheReturnsStaleDuringRefresh(
	t *testing.T,
) {

	now := time.Now()

	var calls atomic.Int32

	cache := &sourceCache{}

	started := make(chan struct{})
	release := make(chan struct{})

	src := Source{
		Name:   "Test",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {

			switch calls.Add(1) {

			case 1:
				return []model.Post{
					{ID: "original"},
				}, nil

			case 2:
				close(started)

				<-release

				return []model.Post{
					{ID: "updated"},
				}, nil

			default:
				t.Fatal("unexpected additional refresh")
				return nil, nil
			}
		},
	}

	clock := func() time.Time {
		return now
	}

	_, err := cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(2 * time.Minute)

	type result struct {
		posts []model.Post
		err   error
	}

	resultChan := make(chan result, 1)

	go func() {

		posts, err := cache.get(src, clock)

		resultChan <- result{
			posts: posts,
			err:   err,
		}
	}()

	select {

	case <-started:

	case <-time.After(time.Second):
		t.Fatal("background refresh did not start")
	}

	select {

	case got := <-resultChan:

		if got.err != nil {
			t.Fatal(got.err)
		}

		if len(got.posts) != 1 ||
			got.posts[0].ID != "original" {

			t.Fatal("stale posts were not returned")
		}

	case <-time.After(time.Second):

		close(release)

		t.Fatal(
			"request waited for the background refresh",
		)
	}

	close(release)

	waitForCacheRefresh(t, cache)

	posts, err := cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 ||
		posts[0].ID != "updated" {

		t.Fatal("background refresh was not stored")
	}
}

func TestSourceCacheStaleRecovery(t *testing.T) {

	now := time.Now()

	var calls atomic.Int32

	cache := &sourceCache{}

	src := Source{
		Name:   "TestExpectedFailure",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {

			if calls.Add(1) > 1 {
				return nil, errors.New(
					"expected network failure from test fixture",
				)
			}

			return []model.Post{
				{ID: "original"},
			}, nil
		},
	}

	clock := func() time.Time {
		return now
	}

	_, err := cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	now = now.Add(2 * time.Minute)

	posts, err := cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 ||
		posts[0].ID != "original" {

		t.Fatal("cached posts were not preserved")
	}

	waitForCacheRefresh(t, cache)

	if calls.Load() != 2 {
		t.Fatalf(
			"expected failed refresh attempt, got %d calls",
			calls.Load(),
		)
	}

	posts, err = cache.get(src, clock)

	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 1 ||
		posts[0].ID != "original" {

		t.Fatal(
			"stale posts were lost after refresh failure",
		)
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

func TestSourceCacheReturnsBeforeImageEnrichment(
	t *testing.T,
) {

	now := time.Now()

	started := make(chan struct{})
	release := make(chan struct{})

	var releaseOnce sync.Once

	releaseEnrichment := func() {
		releaseOnce.Do(func() {
			close(release)
		})
	}

	t.Cleanup(releaseEnrichment)

	cache := &sourceCache{
		enrichPosts: func(posts []model.Post) {

			close(started)

			<-release

			posts[0].Image =
				"https://example.com/image.jpg"
		},
	}

	src := Source{
		Name:   "Test",
		Policy: PolicyStandard,

		Fetch: func() ([]model.Post, error) {

			return []model.Post{
				{
					ID: "1",

					URL: "https://example.com/article",

					ImagePageURL: "https://example.com/article",
				},
			}, nil
		},
	}

	clock := func() time.Time {
		return now
	}

	type result struct {
		posts []model.Post
		err   error
	}

	resultCh := make(chan result, 1)

	go func() {

		posts, err := cache.get(src, clock)

		resultCh <- result{
			posts: posts,
			err:   err,
		}
	}()

	select {

	case result := <-resultCh:

		if result.err != nil {
			t.Fatal(result.err)
		}

		if len(result.posts) != 1 {
			t.Fatal("missing source result")
		}

		if result.posts[0].Image != "" {
			t.Fatal("response waited for image enrichment")
		}

	case <-time.After(2 * time.Second):

		releaseEnrichment()

		t.Fatal("source response blocked on image enrichment")
	}

	select {

	case <-started:

	case <-time.After(2 * time.Second):

		releaseEnrichment()

		t.Fatal("image enrichment did not start")
	}

	releaseEnrichment()

	deadline := time.NewTimer(2 * time.Second)
	defer deadline.Stop()

	ticker := time.NewTicker(time.Millisecond)
	defer ticker.Stop()

	for {

		posts, err := cache.get(src, clock)

		if err != nil {
			t.Fatal(err)
		}

		if len(posts) == 1 &&
			posts[0].Image ==
				"https://example.com/image.jpg" {

			return
		}

		select {

		case <-deadline.C:
			t.Fatal("enriched image was not cached")

		case <-ticker.C:
		}
	}
}

func TestStaleImageEnrichmentCannotOverwriteNewerPosts(
	t *testing.T,
) {

	cache := &sourceCache{
		generation: 2,

		posts: []model.Post{
			{
				ID: "new",
			},
		},

		enrichPosts: func(posts []model.Post) {
			posts[0].Image =
				"https://example.com/old.jpg"
		},
	}

	cache.enrichImages(
		1,
		[]model.Post{
			{
				ID: "old",
			},
		},
	)

	cache.mu.Lock()
	defer cache.mu.Unlock()

	if len(cache.posts) != 1 ||
		cache.posts[0].ID != "new" {

		t.Fatal(
			"stale enrichment overwrote newer posts",
		)
	}

	if cache.posts[0].Image != "" {
		t.Fatal(
			"stale enrichment changed the newer cache",
		)
	}
}

func TestPreserveCachedImages(t *testing.T) {

	cached := []model.Post{
		{
			ID:     "1",
			Source: "Test",
			URL:    "https://example.com/article",

			Image: "https://example.com/cached.jpg",
		},
	}

	posts := []model.Post{
		{
			ID:     "1",
			Source: "Test",
			URL:    "https://example.com/article",
		},
	}

	preserveCachedImages(posts, cached)

	if posts[0].Image !=
		"https://example.com/cached.jpg" {

		t.Fatal(
			"existing image was lost during refresh",
		)
	}
}
