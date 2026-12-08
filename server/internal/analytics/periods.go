package analytics

import (
	"errors"
	"net/url"
	"time"

	_ "time/tzdata"

	"SeeAll/internal/model"
)

var ErrInvalidPeriod = errors.New("invalid analytics period")

const AnalyticsTimezone = "Europe/Athens"
const dateLayout = "2006-01-02"

var analyticsLocation = func() *time.Location {
	loc, err := time.LoadLocation(AnalyticsTimezone)
	if err != nil {
		panic(err)
	}
	return loc
}()

func ResolvePeriod(
	params url.Values,
	now time.Time,
	oldestEvent int64,
) (
	model.AnalyticsPeriod,
	*model.AnalyticsPeriod,
	error,
) {

	var result model.AnalyticsPeriod

	loc := analyticsLocation
	now = now.In(loc)

	kind := params.Get("period")

	if kind == "" {
		kind = "month"
	}

	anchor := now

	if date := params.Get("date"); date != "" {

		parsed, err := time.ParseInLocation(
			dateLayout,
			date,
			loc,
		)

		if err != nil {
			return result, nil, ErrInvalidPeriod
		}

		anchor = parsed
	}

	var start, end, previousStart time.Time
	var bucket string

	switch kind {

	case "day":
		start = midnight(anchor)
		end = start.AddDate(0, 0, 1)
		previousStart = start.AddDate(0, 0, -1)

		bucket = "hour"

	case "month":
		start = time.Date(
			anchor.Year(),
			anchor.Month(),
			1, 0, 0, 0, 0,
			loc,
		)

		end = start.AddDate(0, 1, 0)
		previousStart = start.AddDate(0, -1, 0)

		bucket = "day"

	case "year":
		start = time.Date(
			anchor.Year(),
			time.January,
			1, 0, 0, 0, 0,
			loc,
		)

		end = start.AddDate(1, 0, 0)
		previousStart = start.AddDate(-1, 0, 0)

		bucket = "month"

	case "all":
		start = midnight(now)

		if oldestEvent > 0 {
			oldest := time.Unix(
				oldestEvent, 0,
			).In(loc)

			start = time.Date(
				oldest.Year(),
				oldest.Month(),
				1, 0, 0, 0, 0,
				loc,
			)
		}

		end = midnight(now).AddDate(0, 0, 1)

		bucket = "month"

		if start.AddDate(2, 0, 0).Before(now) {
			bucket = "year"

			start = time.Date(
				start.Year(),
				time.January,
				1, 0, 0, 0, 0,
				loc,
			)
		}

	case "custom":
		from, err := time.ParseInLocation(
			dateLayout,
			params.Get("from"),
			loc,
		)

		if err != nil {
			return result, nil, ErrInvalidPeriod
		}

		to, err := time.ParseInLocation(
			dateLayout,
			params.Get("to"),
			loc,
		)

		if err != nil || to.Before(from) {
			return result, nil, ErrInvalidPeriod
		}

		start = from

		// The requested final date is inclusive.
		end = to.AddDate(0, 0, 1)

		days := calendarDays(start, end)

		if days > 366 {
			return result, nil, ErrInvalidPeriod
		}

		previousStart = start.AddDate(0, 0, -days)

		bucket = "day"

	default:
		return result, nil, ErrInvalidPeriod
	}

	if start.After(now) {
		return result, nil, ErrInvalidPeriod
	}

	// Events use whole Unix seconds.
	// Include events recorded in the current second.
	cutoff := now.Truncate(time.Second).Add(time.Second)

	complete := !end.After(cutoff)

	if end.After(cutoff) {
		end = cutoff
	}

	result = model.AnalyticsPeriod{
		Kind:     kind,
		Timezone: AnalyticsTimezone,
		Bucket:   bucket,
		Start:    start,
		End:      end,
	}

	if kind == "all" {
		return result, nil, nil
	}

	previousEnd := start

	// Compare an unfinished period with the same
	// elapsed duration of the preceding period.
	if !complete {

		candidate := previousStart.Add(
			end.Sub(start),
		)

		if candidate.Before(previousEnd) {
			previousEnd = candidate
		}
	}

	previous := &model.AnalyticsPeriod{
		Kind:     kind,
		Timezone: AnalyticsTimezone,
		Bucket:   bucket,
		Start:    previousStart,
		End:      previousEnd,
	}

	return result, previous, nil
}

func midnight(t time.Time) time.Time {
	return time.Date(
		t.Year(),
		t.Month(),
		t.Day(),
		0, 0, 0, 0,
		t.Location(),
	)
}

func calendarDays(start, end time.Time) int {

	a := time.Date(
		start.Year(),
		start.Month(),
		start.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	b := time.Date(
		end.Year(),
		end.Month(),
		end.Day(),
		0, 0, 0, 0,
		time.UTC,
	)

	return int(b.Sub(a) / (24 * time.Hour))
}
