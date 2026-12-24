package http

import (
	"errors"
	"net/http"
	"testing"
	"time"
)

func TestCheckStatus(t *testing.T) {

	tests := []struct {
		code    int
		wantErr bool
	}{
		{200, false},
		{204, false},
		{299, false},
		{301, true},
		{403, true},
		{404, true},
		{429, true},
		{500, true},
		{503, true},
	}

	for _, tt := range tests {

		resp := &http.Response{
			StatusCode: tt.code,
			Header:     make(http.Header),
		}

		err := CheckStatus(resp)

		if !tt.wantErr {

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			continue
		}

		var statusErr *StatusError

		if !errors.As(err, &statusErr) {
			t.Fatalf("expected StatusError for %d", tt.code)
		}

		if statusErr.StatusCode != tt.code {
			t.Fatalf(
				"expected status %d, got %d",
				tt.code,
				statusErr.StatusCode,
			)
		}
	}
}

func TestCheckStatusRetryAfter(t *testing.T) {

	retryAt := time.Now().
		UTC().
		Truncate(time.Second).
		Add(time.Minute)

	resp := &http.Response{
		StatusCode: http.StatusTooManyRequests,
		Header:     make(http.Header),
	}

	resp.Header.Set(
		"Retry-After",
		retryAt.Format(http.TimeFormat),
	)

	var statusErr *StatusError

	if !errors.As(CheckStatus(resp), &statusErr) {
		t.Fatal("expected StatusError")
	}

	if !statusErr.RetryAt.Equal(retryAt) {
		t.Fatalf(
			"expected retry at %v, got %v",
			retryAt,
			statusErr.RetryAt,
		)
	}
}

func TestParseRetryAfter(t *testing.T) {

	now := time.Date(
		2026, time.December, 23,
		12, 0, 0, 0,
		time.UTC,
	)

	tests := []struct {
		name  string
		value string
		want  time.Time
	}{
		{
			name:  "seconds",
			value: "120",
			want:  now.Add(120 * time.Second),
		},
		{
			name:  "zero",
			value: "0",
			want:  now,
		},
		{
			name:  "whitespace",
			value: " 60 ",
			want:  now.Add(time.Minute),
		},
		{
			name:  "HTTP date",
			value: now.Add(time.Hour).Format(http.TimeFormat),
			want:  now.Add(time.Hour),
		},
		{
			name:  "empty",
			value: "",
		},
		{
			name:  "invalid",
			value: "invalid",
		},
		{
			name:  "negative",
			value: "-10",
		},
		{
			name:  "duration overflow",
			value: "9223372037",
		},
		{
			name:  "integer overflow",
			value: "999999999999999999999999",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			got := parseRetryAfter(tt.value, now)

			if !got.Equal(tt.want) {
				t.Fatalf(
					"expected %v, got %v",
					tt.want,
					got,
				)
			}
		})
	}
}

func TestStatusRetrySignals(t *testing.T) {

	now := time.Unix(1000, 0)

	for _, tt := range []struct {
		code            int
		seconds         int
		limited, future bool
	}{
		{403, 0, true, false},
		{429, 120, true, true},
		{503, -1, false, false},
		{503, 0, false, false},
		{503, 120, false, true},
	} {

		e := &StatusError{
			StatusCode: tt.code,

			RetryAt: now.Add(
				time.Duration(tt.seconds) * time.Second,
			),
		}

		if e.IsForbiddenOrRateLimited() != tt.limited ||
			e.HasFutureRetry(now) != tt.future {

			t.Fatalf(
				"unexpected retry signals for %+v",
				tt,
			)
		}
	}
}
