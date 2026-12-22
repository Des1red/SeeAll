package analytics

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"testing"
	"time"

	"SeeAll/internal/model"
)

func collectTestStats(
	t *testing.T,
	db *sql.DB,
	query string,
	now time.Time,
) model.AnalyticsStats {

	t.Helper()

	params, err := url.ParseQuery(query)

	if err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		t.Fatal(err)
	}

	defer tx.Rollback()

	stats, err := CollectStats(
		ctx, tx, params, now,
	)

	if err != nil {
		t.Fatal(err)
	}

	if err := tx.Commit(); err != nil {
		t.Fatal(err)
	}

	return stats
}

func statsTestID(n int) string {
	return fmt.Sprintf(
		"00000000-0000-4000-8000-%012x",
		n,
	)
}

func TestCollectStats(t *testing.T) {

	db := newTestDB(t)

	today := time.Date(
		2026, 12, 8,
		12, 0, 0, 0,
		analyticsLocation,
	)

	now := today.Add(4 * time.Minute)

	// Visitor A originally visited yesterday.
	a := validPageView()

	a.ID = statsTestID(1)
	a.VisitorID = statsTestID(100)
	a.SessionID = statsTestID(200)

	mustRecord(
		t, db, a,
		today.AddDate(0, 0, -1).Unix(),
	)

	// Visitor A returns today.
	a.ID = statsTestID(2)
	a.SessionID = statsTestID(201)

	mustRecord(t, db, a, today.Unix())

	// Visitor B is completely new.
	b := validPageView()

	b.ID = statsTestID(3)
	b.VisitorID = statsTestID(101)
	b.SessionID = statsTestID(202)
	b.Category = model.AudienceFinance

	mustRecord(t, db, b, today.Unix())

	// Visitor B clicks an article.
	click := validLinkClick()

	click.ID = statsTestID(4)
	click.VisitorID = b.VisitorID
	click.SessionID = b.SessionID
	click.Category = model.AudienceFinance

	mustRecord(
		t, db, click,
		today.Add(time.Minute).Unix(),
	)

	// Visitor B remains active for another minute.
	heartbeat := b

	heartbeat.ID = statsTestID(5)
	heartbeat.EventType = model.AnalyticsHeartbeat
	heartbeat.Category = ""

	mustRecord(
		t, db, heartbeat,
		today.Add(2*time.Minute).Unix(),
	)

	stats := collectTestStats(
		t,
		db,
		"period=day",
		now,
	)

	summary := stats.Summary

	checks := map[string][2]int64{
		"page views": {
			summary.PageViews, 2,
		},
		"link clicks": {
			summary.LinkClicks, 1,
		},
		"unique visitors": {
			summary.UniqueVisitors, 2,
		},
		"new visitors": {
			summary.NewVisitors, 1,
		},
		"returning visitors": {
			summary.ReturningVisitors, 1,
		},
		"sessions": {
			summary.Sessions, 2,
		},
		"active visitors": {
			stats.ActiveVisitors, 2,
		},
		"repeat visitors today": {
			summary.RepeatVisitors, 0,
		},
	}

	for name, values := range checks {

		if values[0] != values[1] {
			t.Errorf(
				"%s: expected %d, got %d",
				name,
				values[1],
				values[0],
			)
		}
	}

	if summary.AvgSessionSeconds != 60 {
		t.Errorf(
			"expected average duration 60, got %v",
			summary.AvgSessionSeconds,
		)
	}

	if summary.ClicksPer100Views != 50 {
		t.Errorf("expected 50 clicks per 100 views")
	}

	if got, want := len(
		stats.Categories,
	), model.AudienceCategoryCount; got != want {

		t.Fatalf(
			"expected %d analytics categories, got %d",
			want,
			got,
		)
	}

	if stats.Categories[0].Category != model.AudienceFinance {
		t.Fatal("finance should rank first")
	}

	if stats.Categories[0].ViewShare != 50 {
		t.Fatal("finance should have 50 percent view share")
	}

	if len(stats.Publishers) != 1 {
		t.Fatal("expected one publisher")
	}

	if stats.Publishers[0].LinkClicks != 1 {
		t.Fatal("incorrect publisher clicks")
	}

	if len(stats.Articles) != 1 {
		t.Fatal("expected one article")
	}

	if stats.Articles[0].ArticleID != click.ArticleID {
		t.Fatal("incorrect ranked article")
	}

	if stats.Hourly[12].PageViews != 2 {
		t.Fatal("incorrect hourly page views")
	}

	if stats.Hourly[12].LinkClicks != 1 {
		t.Fatal("incorrect hourly clicks")
	}

	weekday := (int(today.Weekday()) + 6) % 7

	if stats.Heatmap[weekday][12] != 2 {
		t.Fatal("incorrect heatmap value")
	}

	if len(stats.Traffic) != 13 {
		t.Fatalf(
			"expected 13 elapsed hourly buckets, got %d",
			len(stats.Traffic),
		)
	}

	if stats.Traffic[0].PageViews != 0 {
		t.Fatal("empty traffic bucket was not zero-filled")
	}

	if stats.Traffic[12].PageViews != 2 {
		t.Fatal("incorrect traffic chart value")
	}

	if stats.Comparison == nil {
		t.Fatal("missing previous period")
	}

	if stats.Comparison.Previous.PageViews != 1 {
		t.Fatal("incorrect previous page view count")
	}

	growth := stats.Comparison.Change["page_views"]

	if growth == nil || *growth != 100 {
		t.Fatal("expected 100 percent page view growth")
	}

	// Visitor A has two distinct sessions all-time.
	allTime := collectTestStats(
		t, db, "period=all", now,
	)

	if allTime.Summary.RepeatVisitors != 1 {
		t.Fatal("incorrect all-time repeat visitor count")
	}

	if allTime.Summary.UniqueVisitors != 2 {
		t.Fatal("incorrect all-time unique visitor count")
	}

	if allTime.Comparison != nil {
		t.Fatal("all-time must not include comparison")
	}
}

func TestCollectStatsEmptyDatabase(t *testing.T) {

	db := newTestDB(t)

	now := time.Date(
		2026, 12, 8,
		18, 0, 0, 0,
		analyticsLocation,
	)

	stats := collectTestStats(
		t,
		db,
		"period=day&date=2026-12-01",
		now,
	)

	if stats.Summary.PageViews != 0 ||
		stats.Summary.UniqueVisitors != 0 ||
		stats.Summary.Sessions != 0 {

		t.Fatal("empty database returned non-zero stats")
	}

	if stats.Summary.ClicksPer100Views != 0 {
		t.Fatal("zero views must return a zero click ratio")
	}

	if len(stats.Traffic) != 24 {
		t.Fatal("expected 24 zero-filled hours")
	}

	if got, want := len(
		stats.Categories,
	), model.AudienceCategoryCount; got != want {

		t.Fatalf(
			"expected %d analytics categories, got %d",
			want,
			got,
		)
	}

	if stats.Publishers == nil ||
		stats.Articles == nil {

		t.Fatal("empty ranking arrays must not be nil")
	}

	for _, point := range stats.Traffic {

		if point.PageViews != 0 || point.LinkClicks != 0 {
			t.Fatal("non-zero empty traffic bucket")
		}
	}
}

func TestCollectStatsDateBoundary(t *testing.T) {

	db := newTestDB(t)

	start := time.Date(
		2026, 12, 1,
		0, 0, 0, 0,
		analyticsLocation,
	)

	end := start.AddDate(0, 0, 1)

	now := end.AddDate(0, 0, 1)

	timestamps := []time.Time{
		start.Add(-time.Second),
		start,
		end.Add(-time.Second),
		end,
	}

	for i, timestamp := range timestamps {

		event := validPageView()

		event.ID = statsTestID(i + 1)
		event.VisitorID = statsTestID(i + 100)
		event.SessionID = statsTestID(i + 200)

		mustRecord(
			t, db, event, timestamp.Unix(),
		)
	}

	stats := collectTestStats(
		t,
		db,
		"period=day&date=2026-12-01",
		now,
	)

	if stats.Summary.PageViews != 2 {
		t.Fatalf(
			"expected 2 views, got %d",
			stats.Summary.PageViews,
		)
	}

	if stats.Hourly[0].PageViews != 1 {
		t.Fatal("missing midnight event")
	}

	if stats.Hourly[23].PageViews != 1 {
		t.Fatal("missing final event of the day")
	}
}

func TestCollectStatsDSTBuckets(t *testing.T) {

	db := newTestDB(t)

	now := time.Date(
		2026, 12, 8,
		18, 0, 0, 0,
		analyticsLocation,
	)

	spring := collectTestStats(
		t,
		db,
		"period=day&date=2026-03-29",
		now,
	)

	if len(spring.Traffic) != 23 {
		t.Fatal("spring day must contain 23 buckets")
	}

	autumn := collectTestStats(
		t,
		db,
		"period=day&date=2026-10-25",
		now,
	)

	if len(autumn.Traffic) != 25 {
		t.Fatal("autumn day must contain 25 buckets")
	}

	labels := make(map[string]bool)

	for _, bucket := range autumn.Traffic {

		if labels[bucket.Label] {
			t.Fatal("duplicate daylight-saving hour label")
		}

		labels[bucket.Label] = true
	}
}

func TestPercentChange(t *testing.T) {

	tests := []struct {
		current  int64
		previous int64
		want     float64
		wantNil  bool
	}{
		{200, 100, 100, false},
		{100, 200, -50, false},
		{100, 100, 0, false},
		{0, 100, -100, false},
		{0, 0, 0, false},
		{100, 0, 0, true},
	}

	for _, tt := range tests {

		result := percentChange(
			tt.current,
			tt.previous,
		)

		if tt.wantNil {

			if result != nil {
				t.Fatal("expected undefined growth")
			}

			continue
		}

		if result == nil || *result != tt.want {
			t.Fatalf(
				"incorrect growth for %d -> %d",
				tt.previous,
				tt.current,
			)
		}
	}
}
