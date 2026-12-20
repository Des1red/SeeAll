package analytics

import (
	"context"
	"database/sql"
	"sort"

	"SeeAll/internal/model"
)

func collectCategories(
	ctx context.Context,
	tx *sql.Tx,
	period model.AnalyticsPeriod,
	totalViews int64,
) ([]model.AnalyticsCategory, error) {

	categories := []string{
		model.AudienceAll,
		model.AudienceDaily,
		model.AudienceGeneral,
		model.AudienceGreece,
		model.AudienceTech,
		model.AudienceSports,
		model.AudienceFinance,
	}

	results := make(
		[]model.AnalyticsCategory, 0,
	)

	index := make(map[string]int)

	for _, category := range categories {

		index[category] = len(results)

		results = append(
			results,
			model.AnalyticsCategory{
				Category: category,
			},
		)
	}

	rows, err := tx.QueryContext(ctx, `
		SELECT
			category,

			COUNT(CASE
				WHEN event_type = 'page_view'
				THEN 1
			END),

			COUNT(CASE
				WHEN event_type = 'link_click'
				THEN 1
			END),

			COUNT(DISTINCT visitor_id)

		FROM analytics_events

		WHERE created_at >= ?
		AND created_at < ?

		AND event_type IN (
			'page_view',
			'link_click'
		)

		GROUP BY category
	`,
		period.Start.Unix(),
		period.End.Unix(),
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var category model.AnalyticsCategory

		if err := rows.Scan(
			&category.Category,
			&category.PageViews,
			&category.LinkClicks,
			&category.UniqueVisitors,
		); err != nil {
			return nil, err
		}

		category.ViewShare = percentage(
			category.PageViews,
			totalViews,
		)

		category.ClicksPer100Views = percentage(
			category.LinkClicks,
			category.PageViews,
		)

		if i, ok := index[category.Category]; ok {
			results[i] = category
		}
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	sort.Slice(results, func(i, j int) bool {

		if results[i].PageViews != results[j].PageViews {
			return results[i].PageViews >
				results[j].PageViews
		}

		if results[i].LinkClicks != results[j].LinkClicks {
			return results[i].LinkClicks >
				results[j].LinkClicks
		}

		return results[i].Category <
			results[j].Category
	})

	return results, nil
}

func collectPublishers(
	ctx context.Context,
	tx *sql.Tx,
	period model.AnalyticsPeriod,
) ([]model.AnalyticsPublisher, error) {

	results := make(
		[]model.AnalyticsPublisher, 0,
	)

	rows, err := tx.QueryContext(ctx, `
		SELECT
			source,
			COUNT(*) AS clicks

		FROM analytics_events

		WHERE event_type = 'link_click'

		AND created_at >= ?
		AND created_at < ?

		GROUP BY source

		ORDER BY clicks DESC, source ASC
		LIMIT 20
	`,
		period.Start.Unix(),
		period.End.Unix(),
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var publisher model.AnalyticsPublisher

		if err := rows.Scan(
			&publisher.Source,
			&publisher.LinkClicks,
		); err != nil {
			return nil, err
		}

		results = append(results, publisher)
	}

	return results, rows.Err()
}

func collectArticles(
	ctx context.Context,
	tx *sql.Tx,
	period model.AnalyticsPeriod,
) ([]model.AnalyticsArticle, error) {

	results := make(
		[]model.AnalyticsArticle, 0,
	)

	rows, err := tx.QueryContext(ctx, `
		WITH ranked AS (

			SELECT
				article_id,
				article_title,
				article_url,
				source,

				COUNT(*) OVER (
					PARTITION BY source, article_id
				) AS clicks,

				ROW_NUMBER() OVER (
					PARTITION BY source, article_id
					ORDER BY created_at DESC, id DESC
				) AS row_number

			FROM analytics_events

			WHERE event_type = 'link_click'

			AND created_at >= ?
			AND created_at < ?
		)

		SELECT
			article_id,
			article_title,
			article_url,
			source,
			clicks

		FROM ranked

		WHERE row_number = 1

		ORDER BY clicks DESC, source ASC, article_id ASC
		LIMIT 20
	`,
		period.Start.Unix(),
		period.End.Unix(),
	)

	if err != nil {
		return nil, err
	}

	defer rows.Close()

	for rows.Next() {

		var article model.AnalyticsArticle

		if err := rows.Scan(
			&article.ArticleID,
			&article.ArticleTitle,
			&article.ArticleURL,
			&article.Source,
			&article.LinkClicks,
		); err != nil {
			return nil, err
		}

		results = append(results, article)
	}

	return results, rows.Err()
}
