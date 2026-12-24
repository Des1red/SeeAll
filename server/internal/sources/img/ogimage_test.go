package img

import (
	"fmt"
	"testing"
	"time"

	feedhttp "SeeAll/internal/http"
)

func TestOGExpiry(t *testing.T) {

	now := time.Unix(1000, 0)

	for _, delay := range []time.Duration{
		-time.Minute,
		0,
		5 * time.Second,
		30 * time.Minute,
	} {

		err := fmt.Errorf(
			"article: %w",
			&feedhttp.StatusError{
				StatusCode: 429,
				RetryAt:    now.Add(delay),
			},
		)

		want := now.Add(
			max(ogNegativeTTL, delay),
		)

		if got := ogExpiry(now, "", err); !got.Equal(want) {

			t.Fatalf(
				"got %v, want %v",
				got,
				want,
			)
		}
	}

	if !ogExpiry(
		now,
		"image",
		nil,
	).Equal(now.Add(ogCacheTTL)) {

		t.Fatal("positive image TTL changed")
	}
}
