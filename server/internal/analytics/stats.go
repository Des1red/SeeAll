package analytics

import (
	"context"
	"database/sql"
	"net/url"
	"time"

	"SeeAll/internal/model"
)

func CollectStats(
	ctx context.Context,
	tx *sql.Tx,
	params url.Values,
	now time.Time,
) (model.AnalyticsStats, error) {

	var stats model.AnalyticsStats

	var oldest int64

	if params.Get("period") == "all" {

		err := tx.QueryRowContext(ctx, `
			SELECT COALESCE(MIN(created_at), 0)
			FROM analytics_events
		`).Scan(&oldest)

		if err != nil {
			return stats, err
		}
	}

	period, previous, err := ResolvePeriod(
		params,
		now,
		oldest,
	)

	if err != nil {
		return stats, err
	}

	stats.Period = period

	stats.Summary, err = collectSummary(
		ctx, tx, period,
	)

	if err != nil {
		return stats, err
	}

	if previous != nil {

		summary, err := collectSummary(
			ctx, tx, *previous,
		)

		if err != nil {
			return stats, err
		}

		stats.Comparison = comparePeriods(
			stats.Summary,
			summary,
			*previous,
		)
	}

	stats.ActiveVisitors, err = collectActiveVisitors(
		ctx, tx, now,
	)

	if err != nil {
		return stats, err
	}

	if err := collectTraffic(
		ctx, tx, &stats,
	); err != nil {
		return stats, err
	}

	stats.Categories, err = collectCategories(
		ctx, tx, period, stats.Summary.PageViews,
	)

	if err != nil {
		return stats, err
	}

	stats.Publishers, err = collectPublishers(
		ctx, tx, period,
	)

	if err != nil {
		return stats, err
	}

	stats.Articles, err = collectArticles(
		ctx, tx, period,
	)

	if err != nil {
		return stats, err
	}

	return stats, nil
}

func collectSummary(
	ctx context.Context,
	tx *sql.Tx,
	period model.AnalyticsPeriod,
) (model.AnalyticsSummary, error) {

	var summary model.AnalyticsSummary

	start := period.Start.Unix()
	end := period.End.Unix()

	err := tx.QueryRowContext(ctx, `
		SELECT
			COUNT(CASE
				WHEN e.event_type = 'page_view'
				THEN 1
			END),

			COUNT(CASE
				WHEN e.event_type = 'link_click'
				THEN 1
			END),

			COUNT(DISTINCT e.visitor_id),

			COUNT(DISTINCT CASE
				WHEN v.first_seen_at >= ?
				THEN e.visitor_id
			END),

			COUNT(DISTINCT CASE
				WHEN v.first_seen_at < ?
				THEN e.visitor_id
			END)

		FROM analytics_events e

		JOIN analytics_visitors v
			ON v.id = e.visitor_id

		WHERE e.created_at >= ?
		AND e.created_at < ?
	`,
		start,
		start,
		start,
		end,
	).Scan(
		&summary.PageViews,
		&summary.LinkClicks,
		&summary.UniqueVisitors,
		&summary.NewVisitors,
		&summary.ReturningVisitors,
	)

	if err != nil {
		return summary, err
	}

	err = tx.QueryRowContext(ctx, `
		SELECT
			COUNT(*),

			COALESCE(
				AVG(
					MIN(last_seen_at, ?) - started_at
				),
				0
			)

		FROM analytics_sessions

		WHERE started_at >= ?
		AND started_at < ?
	`,
		end-1,
		start,
		end,
	).Scan(
		&summary.Sessions,
		&summary.AvgSessionSeconds,
	)

	if err != nil {
		return summary, err
	}

	err = tx.QueryRowContext(ctx, `
	SELECT COUNT(*)

	FROM (
		SELECT visitor_id

		FROM analytics_events

		WHERE created_at >= ?
		AND created_at < ?

		GROUP BY visitor_id

		HAVING COUNT(DISTINCT session_id) > 1
	)
`,
		start,
		end,
	).Scan(&summary.RepeatVisitors)

	if err != nil {
		return summary, err
	}

	summary.ClicksPer100Views = percentage(
		summary.LinkClicks,
		summary.PageViews,
	)

	return summary, nil
}

func collectActiveVisitors(
	ctx context.Context,
	tx *sql.Tx,
	now time.Time,
) (int64, error) {

	var count int64

	cutoff := now.Add(
		-ActiveVisitorTimeout,
	).Unix()

	err := tx.QueryRowContext(ctx, `
		SELECT COUNT(*)

		FROM analytics_visitors

		WHERE last_seen_at >= ?
		AND last_seen_at <= ?
	`,
		cutoff,
		now.Unix(),
	).Scan(&count)

	return count, err
}

func comparePeriods(
	current model.AnalyticsSummary,
	previous model.AnalyticsSummary,
	period model.AnalyticsPeriod,
) *model.AnalyticsComparison {

	return &model.AnalyticsComparison{
		Period:   period,
		Previous: previous,

		Change: map[string]*float64{

			"page_views": percentChange(
				current.PageViews,
				previous.PageViews,
			),

			"link_clicks": percentChange(
				current.LinkClicks,
				previous.LinkClicks,
			),

			"unique_visitors": percentChange(
				current.UniqueVisitors,
				previous.UniqueVisitors,
			),

			"new_visitors": percentChange(
				current.NewVisitors,
				previous.NewVisitors,
			),

			"returning_visitors": percentChange(
				current.ReturningVisitors,
				previous.ReturningVisitors,
			),

			"sessions": percentChange(
				current.Sessions,
				previous.Sessions,
			),
		},
	}
}

func percentage(value, total int64) float64 {

	if total <= 0 {
		return 0
	}

	return float64(value) /
		float64(total) * 100
}

func percentChange(
	current, previous int64,
) *float64 {

	if previous == 0 {

		if current == 0 {
			value := float64(0)
			return &value
		}

		// Growth from zero has no finite percentage.
		return nil
	}

	value := float64(current-previous) /
		float64(previous) * 100

	return &value
}
