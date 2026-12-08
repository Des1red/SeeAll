package analytics

import (
	"context"
	"database/sql"
	"time"

	"SeeAll/internal/model"
)

func collectTraffic(
	ctx context.Context,
	tx *sql.Tx,
	stats *model.AnalyticsStats,
) error {

	period := stats.Period

	stats.Traffic = make(
		[]model.AnalyticsTraffic, 0,
	)

	index := make(map[string]int)

	// Create empty chart buckets first.
	// Periods with no traffic must still appear.
	for cursor := period.Start; cursor.Before(period.End); {

		label := trafficLabel(
			cursor,
			period.Bucket,
		)

		index[label] = len(stats.Traffic)

		stats.Traffic = append(
			stats.Traffic,
			model.AnalyticsTraffic{
				Label: label,
			},
		)

		cursor = nextBucket(
			cursor,
			period.Bucket,
		)
	}

	for hour := 0; hour < 24; hour++ {
		stats.Hourly[hour].Hour = hour
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT
			(created_at / 3600) * 3600 AS hour_start,

			COUNT(CASE
				WHEN event_type = 'page_view'
				THEN 1
			END),

			COUNT(CASE
				WHEN event_type = 'link_click'
				THEN 1
			END)

		FROM analytics_events

		WHERE created_at >= ?
		AND created_at < ?

		AND event_type IN (
			'page_view',
			'link_click'
		)

		GROUP BY hour_start
		ORDER BY hour_start
	`,
		period.Start.Unix(),
		period.End.Unix(),
	)

	if err != nil {
		return err
	}

	defer rows.Close()

	for rows.Next() {

		var timestamp int64
		var views int64
		var clicks int64

		if err := rows.Scan(
			&timestamp,
			&views,
			&clicks,
		); err != nil {
			return err
		}

		local := time.Unix(
			timestamp, 0,
		).In(analyticsLocation)

		label := trafficLabel(
			local,
			period.Bucket,
		)

		if i, ok := index[label]; ok {

			stats.Traffic[i].PageViews += views
			stats.Traffic[i].LinkClicks += clicks
		}

		hour := local.Hour()

		stats.Hourly[hour].PageViews += views
		stats.Hourly[hour].LinkClicks += clicks

		// Go uses Sunday = 0.
		// Convert to Monday = 0.
		weekday := (int(local.Weekday()) + 6) % 7

		stats.Heatmap[weekday][hour] += views
	}

	return rows.Err()
}

func trafficLabel(
	t time.Time,
	bucket string,
) string {

	switch bucket {

	case "hour":
		return t.Format("2006-01-02T15:00:00Z07:00")

	case "day":
		return t.Format("2006-01-02")

	case "month":
		return t.Format("2006-01")

	case "year":
		return t.Format("2006")

	default:
		return t.Format(time.RFC3339)
	}
}

func nextBucket(
	t time.Time,
	bucket string,
) time.Time {

	switch bucket {

	case "hour":
		return t.Add(time.Hour)

	case "day":
		return t.AddDate(0, 0, 1)

	case "month":
		return t.AddDate(0, 1, 0)

	case "year":
		return t.AddDate(1, 0, 0)

	default:
		panic("unknown analytics bucket")
	}
}
