package http

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"
)

type StatusError struct {
	StatusCode int
	RetryAt    time.Time
}

func (e *StatusError) Error() string {
	return fmt.Sprintf(
		"upstream returned HTTP %d",
		e.StatusCode,
	)
}

func (e *StatusError) IsForbiddenOrRateLimited() bool {
	return e.StatusCode == http.StatusForbidden ||
		e.StatusCode == http.StatusTooManyRequests
}

func (e *StatusError) HasFutureRetry(now time.Time) bool {
	return e.RetryAt.After(now)
}

func CheckStatus(resp *http.Response) error {

	if resp.StatusCode >= 200 &&
		resp.StatusCode < 300 {

		return nil
	}

	return &StatusError{
		StatusCode: resp.StatusCode,

		RetryAt: parseRetryAfter(
			resp.Header.Get("Retry-After"),
			time.Now(),
		),
	}
}

func parseRetryAfter(
	value string,
	now time.Time,
) time.Time {

	value = strings.TrimSpace(value)

	if value == "" {
		return time.Time{}
	}

	seconds, err := strconv.ParseInt(value, 10, 64)

	const maxSeconds = (1<<63 - 1) / int64(time.Second)

	if err == nil &&
		seconds >= 0 &&
		seconds <= maxSeconds {

		return now.Add(
			time.Duration(seconds) * time.Second,
		)
	}

	if date, err := http.ParseTime(value); err == nil {
		return date
	}

	return time.Time{}
}
