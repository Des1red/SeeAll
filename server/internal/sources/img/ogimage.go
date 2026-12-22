package img

import (
	"context"
	"html"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"sync"
	"time"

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

var ogClient = newOGClient()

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
) string {

	req, err := http.NewRequestWithContext(
		ctx,
		http.MethodGet,
		articleURL,
		nil,
	)

	if err != nil {
		return ""
	}

	if err := validateOGURL(req.URL); err != nil {
		return ""
	}

	resp, err := ogClient.Do(req)

	if err != nil {
		return ""
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return ""
	}

	body, err := io.ReadAll(
		io.LimitReader(resp.Body, 65536),
	)

	if err != nil {
		return ""
	}

	match := ogImageRegex.FindSubmatch(body)

	if len(match) < 2 {
		return ""
	}

	imageURL, err := url.Parse(
		html.UnescapeString(string(match[1])),
	)

	if err != nil {
		return ""
	}

	imageURL = resp.Request.URL.ResolveReference(
		imageURL,
	)

	if err := validateOGURL(imageURL); err != nil {
		return ""
	}

	return CleanImageURL(imageURL.String())
}

func fetchOGImage(
	ctx context.Context,
	rawURL string,
) string {

	u, err := url.Parse(rawURL)

	if err != nil || validateOGURL(u) != nil {
		return ""
	}

	u.Fragment = ""

	key := u.String()

	ogCacheMu.RLock()

	entry, exists := ogCache[key]

	ogCacheMu.RUnlock()

	if exists && time.Now().Before(entry.ExpiresAt) {
		return entry.Image
	}

	select {

	case ogSlots <- struct{}{}:
		defer func() {
			<-ogSlots
		}()

	case <-ctx.Done():
		return ""
	}

	result := fetchOGImageUncached(ctx, key)

	if ctx.Err() != nil {
		return result
	}

	ttl := ogCacheTTL

	if result == "" {
		ttl = ogNegativeTTL
	}

	ogCacheMu.Lock()
	defer ogCacheMu.Unlock()

	if _, exists := ogCache[key]; !exists &&
		len(ogCache) >= ogCacheLimit {

		for existingKey := range ogCache {
			delete(ogCache, existingKey)
			break
		}
	}

	ogCache[key] = ogCacheEntry{
		Image:     result,
		ExpiresAt: time.Now().Add(ttl),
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
