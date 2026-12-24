package img

import (
	"context"
	"errors"
	"html"
	"net/url"
	"regexp"
	"sync"
	"time"

	feedhttp "SeeAll/internal/http"
	"SeeAll/internal/model"
)

const (
	ogMaxConcurrent = 32
	ogCacheLimit    = 4096

	ogCacheTTL     = 30 * time.Minute
	ogNegativeTTL  = time.Minute
	ogBatchTimeout = 6 * time.Second
)

var ogImageRegex = regexp.MustCompile(
	`(?i)<meta[^>]+property=["']og:image["'][^>]+content=["']([^"']+)`,
)

var ogSlots = make(chan struct{}, ogMaxConcurrent)

type ogCacheEntry struct {
	Image     string
	ExpiresAt time.Time
}

var (
	ogCache   = make(map[string]ogCacheEntry)
	ogCacheMu sync.RWMutex
)

func fetchOGImageUncached(
	ctx context.Context,
	articleURL string,
) (string, error) {

	resp, err := feedhttp.FetchHTMLPrefix(
		ctx,
		articleURL,
	)

	if err != nil {
		return "", err
	}

	return extractOGImage(resp), nil
}

func extractOGImage(
	resp *feedhttp.HTMLResponse,
) string {

	match := ogImageRegex.FindSubmatch(
		resp.Body,
	)

	if len(match) < 2 {
		return ""
	}

	imageURL, err := url.Parse(
		html.UnescapeString(string(match[1])),
	)

	if err != nil {
		return ""
	}

	imageURL = resp.FinalURL.ResolveReference(
		imageURL,
	)

	if err := feedhttp.ValidateExternalURL(imageURL); err != nil {
		return ""
	}

	return CleanImageURL(imageURL.String())
}

func ogExpiry(
	now time.Time,
	image string,
	err error,
) time.Time {

	if image != "" {
		return now.Add(ogCacheTTL)
	}

	next := now.Add(ogNegativeTTL)

	var status *feedhttp.StatusError

	if errors.As(err, &status) &&
		status.RetryAt.After(next) {

		return status.RetryAt
	}

	return next
}

func cachedOGImage(key string) (string, bool) {

	ogCacheMu.RLock()

	entry, ok := ogCache[key]

	ogCacheMu.RUnlock()

	return entry.Image,
		ok && time.Now().Before(entry.ExpiresAt)
}

func fetchOGImage(
	ctx context.Context,
	rawURL string,
) string {

	u, err := url.Parse(rawURL)

	if err != nil || feedhttp.ValidateExternalURL(u) != nil {
		return ""
	}

	u.Fragment = ""

	key := u.String()

	if image, ok := cachedOGImage(key); ok {
		return image
	}

	select {

	case ogSlots <- struct{}{}:
		defer func() {
			<-ogSlots
		}()

	case <-ctx.Done():
		return ""
	}

	// Another request may have populated the cache
	// while this request was waiting for a slot.
	if image, ok := cachedOGImage(key); ok {
		return image
	}

	result, err := fetchOGImageUncached(ctx, key)

	if ctx.Err() != nil {
		return result
	}

	expires := ogExpiry(
		time.Now(),
		result,
		err,
	)

	ogCacheMu.Lock()
	defer ogCacheMu.Unlock()

	// Preserve a concurrent success or longer cooldown.
	if old, ok := ogCache[key]; ok &&
		result == "" &&
		time.Now().Before(old.ExpiresAt) &&
		(old.Image != "" || old.ExpiresAt.After(expires)) {

		return old.Image
	}

	if _, exists := ogCache[key]; !exists &&
		len(ogCache) >= ogCacheLimit {

		for existingKey := range ogCache {
			delete(ogCache, existingKey)
			break
		}
	}

	ogCache[key] = ogCacheEntry{
		Image:     result,
		ExpiresAt: expires,
	}

	return result
}

func EnrichWithOGImagesFrom(
	posts []model.Post,
	sourceURL func(model.Post) string,
) {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		ogBatchTimeout,
	)

	defer cancel()

	var wg sync.WaitGroup

	for i := range posts {

		if posts[i].Image != "" {
			continue
		}

		articleURL := sourceURL(posts[i])

		if articleURL == "" {
			continue
		}

		wg.Add(1)

		go func(i int, articleURL string) {

			defer wg.Done()

			posts[i].Image = fetchOGImage(
				ctx,
				articleURL,
			)

		}(i, articleURL)
	}

	wg.Wait()
}

func EnrichWithOGImages(posts []model.Post) {

	EnrichWithOGImagesFrom(
		posts,
		func(post model.Post) string {
			return post.ImagePageURL
		},
	)
}
