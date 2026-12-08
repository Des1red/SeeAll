package model

import "time"

type AnalyticsPeriod struct {
	Kind     string    `json:"kind"`
	Timezone string    `json:"timezone"`
	Bucket   string    `json:"bucket"`
	Start    time.Time `json:"start"`
	End      time.Time `json:"end"`
}

type AnalyticsSummary struct {
	PageViews         int64   `json:"page_views"`
	LinkClicks        int64   `json:"link_clicks"`
	UniqueVisitors    int64   `json:"unique_visitors"`
	NewVisitors       int64   `json:"new_visitors"`
	ReturningVisitors int64   `json:"returning_visitors"`
	Sessions          int64   `json:"sessions"`
	AvgSessionSeconds float64 `json:"avg_session_seconds"`
	ClicksPer100Views float64 `json:"clicks_per_100_views"`
	RepeatVisitors    int64   `json:"repeat_visitors"`
}

type AnalyticsComparison struct {
	Period   AnalyticsPeriod     `json:"period"`
	Previous AnalyticsSummary    `json:"previous"`
	Change   map[string]*float64 `json:"change_percent"`
}

type AnalyticsTraffic struct {
	Label      string `json:"label"`
	PageViews  int64  `json:"page_views"`
	LinkClicks int64  `json:"link_clicks"`
}

type AnalyticsHour struct {
	Hour       int   `json:"hour"`
	PageViews  int64 `json:"page_views"`
	LinkClicks int64 `json:"link_clicks"`
}

type AnalyticsCategory struct {
	Category          string  `json:"category"`
	PageViews         int64   `json:"page_views"`
	LinkClicks        int64   `json:"link_clicks"`
	UniqueVisitors    int64   `json:"unique_visitors"`
	ViewShare         float64 `json:"view_share"`
	ClicksPer100Views float64 `json:"clicks_per_100_views"`
}

type AnalyticsPublisher struct {
	Source     string `json:"source"`
	LinkClicks int64  `json:"link_clicks"`
}

type AnalyticsArticle struct {
	ArticleID    string `json:"article_id"`
	ArticleTitle string `json:"article_title"`
	ArticleURL   string `json:"article_url"`
	Source       string `json:"source"`
	LinkClicks   int64  `json:"link_clicks"`
}

type AnalyticsStats struct {
	Period         AnalyticsPeriod      `json:"period"`
	Summary        AnalyticsSummary     `json:"summary"`
	Comparison     *AnalyticsComparison `json:"comparison"`
	ActiveVisitors int64                `json:"active_visitors"`

	Traffic    []AnalyticsTraffic   `json:"traffic"`
	Categories []AnalyticsCategory  `json:"categories"`
	Publishers []AnalyticsPublisher `json:"publishers"`
	Articles   []AnalyticsArticle   `json:"articles"`

	Hourly  [24]AnalyticsHour `json:"hourly"`
	Heatmap [7][24]int64      `json:"heatmap"`
}
