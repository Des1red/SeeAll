package analytics

import (
	"errors"
	"net/url"
	"testing"
	"time"
)

func TestResolvePeriod(t *testing.T) {

	now := time.Date(
		2026, 12, 8,
		18, 30, 0, 0,
		analyticsLocation,
	)

	tests := []struct {
		name       string
		query      string
		wantStart  string
		wantEnd    string
		wantBucket string
	}{
		{
			name:       "historical day",
			query:      "period=day&date=2026-12-01",
			wantStart:  "2026-12-01",
			wantEnd:    "2026-12-02",
			wantBucket: "hour",
		},
		{
			name:       "historical month",
			query:      "period=month&date=2026-11-15",
			wantStart:  "2026-11-01",
			wantEnd:    "2026-12-01",
			wantBucket: "day",
		},
		{
			name:       "historical year",
			query:      "period=year&date=2025-06-10",
			wantStart:  "2025-01-01",
			wantEnd:    "2026-01-01",
			wantBucket: "month",
		},
		{
			name:       "custom inclusive end date",
			query:      "period=custom&from=2026-11-01&to=2026-11-07",
			wantStart:  "2026-11-01",
			wantEnd:    "2026-11-08",
			wantBucket: "day",
		},
		{
			name:       "leap year February",
			query:      "period=month&date=2024-02-15",
			wantStart:  "2024-02-01",
			wantEnd:    "2024-03-01",
			wantBucket: "day",
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			params, err := url.ParseQuery(tt.query)

			if err != nil {
				t.Fatal(err)
			}

			period, previous, err := ResolvePeriod(
				params,
				now,
				0,
			)

			if err != nil {
				t.Fatal(err)
			}

			if period.Start.Format(dateLayout) != tt.wantStart {
				t.Fatalf("unexpected start: %v", period.Start)
			}

			if period.End.Format(dateLayout) != tt.wantEnd {
				t.Fatalf("unexpected end: %v", period.End)
			}

			if period.Bucket != tt.wantBucket {
				t.Fatalf("unexpected bucket: %s", period.Bucket)
			}

			if previous == nil {
				t.Fatal("expected previous period")
			}

			if !previous.End.Equal(period.Start) {
				t.Fatal("previous period has incorrect end")
			}
		})
	}
}

func TestResolvePeriodInvalid(t *testing.T) {

	now := time.Date(
		2026, 12, 8,
		18, 0, 0, 0,
		analyticsLocation,
	)

	tests := []string{
		"period=invalid",
		"period=day&date=invalid",
		"period=day&date=2026-02-30",
		"period=day&date=2027-01-01",
		"period=custom",
		"period=custom&from=2026-01-05&to=2026-01-01",
		"period=custom&from=2024-01-01&to=2026-01-01",
	}

	for _, query := range tests {

		t.Run(query, func(t *testing.T) {

			params, err := url.ParseQuery(query)

			if err != nil {
				t.Fatal(err)
			}

			_, _, err = ResolvePeriod(
				params,
				now,
				0,
			)

			if !errors.Is(err, ErrInvalidPeriod) {
				t.Fatalf(
					"expected ErrInvalidPeriod, got %v",
					err,
				)
			}
		})
	}
}

func TestResolveCurrentPeriod(t *testing.T) {

	now := time.Date(
		2026, 12, 8,
		18, 30, 0, 0,
		analyticsLocation,
	)

	period, previous, err := ResolvePeriod(
		url.Values{},
		now,
		0,
	)

	if err != nil {
		t.Fatal(err)
	}

	if period.Kind != "month" {
		t.Fatal("default period must be month")
	}

	if !period.End.Equal(now.Add(time.Second)) {
		t.Fatalf("incorrect cutoff: %v", period.End)
	}

	if previous == nil {
		t.Fatal("missing comparison period")
	}

	if previous.End.Sub(previous.Start) !=
		period.End.Sub(period.Start) {

		t.Fatal("comparison durations do not match")
	}
}

func TestResolveAllTime(t *testing.T) {

	now := time.Date(
		2026, 12, 8,
		18, 0, 0, 0,
		analyticsLocation,
	)

	oldest := time.Date(
		2023, 5, 15,
		12, 0, 0, 0,
		analyticsLocation,
	)

	period, previous, err := ResolvePeriod(
		url.Values{"period": {"all"}},
		now,
		oldest.Unix(),
	)

	if err != nil {
		t.Fatal(err)
	}

	if previous != nil {
		t.Fatal("all-time must not have a comparison")
	}

	if period.Bucket != "year" {
		t.Fatalf("expected yearly buckets")
	}

	if period.Start.Format(dateLayout) != "2023-01-01" {
		t.Fatalf("incorrect start: %v", period.Start)
	}
}

func TestResolveDSTDays(t *testing.T) {

	now := time.Date(
		2026, 12, 8,
		18, 0, 0, 0,
		analyticsLocation,
	)

	tests := []struct {
		date  string
		hours int
	}{
		{"2026-03-28", 24},
		{"2026-03-29", 23},
		{"2026-10-25", 25},
	}

	for _, tt := range tests {

		t.Run(tt.date, func(t *testing.T) {

			period, _, err := ResolvePeriod(
				url.Values{
					"period": {"day"},
					"date":   {tt.date},
				},
				now,
				0,
			)

			if err != nil {
				t.Fatal(err)
			}

			hours := int(
				period.End.Sub(period.Start).Hours(),
			)

			if hours != tt.hours {
				t.Fatalf(
					"expected %d hours, got %d",
					tt.hours,
					hours,
				)
			}
		})
	}
}
