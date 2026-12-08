package analytics

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"SeeAll/internal/model"

	_ "github.com/mattn/go-sqlite3"
)

const (
	testTimestamp int64 = 1700000000

	secondEventID = "44444444-4444-4444-8444-444444444444"
	thirdEventID  = "55555555-5555-4555-8555-555555555555"

	secondVisitorID = "66666666-6666-4666-8666-666666666666"
	secondSessionID = "77777777-7777-4777-8777-777777777777"
)

func newTestDB(t *testing.T) *sql.DB {
	t.Helper()

	path := filepath.Join(
		t.TempDir(),
		"analytics.db",
	)

	db, err := sql.Open(
		"sqlite3",
		path+"?_foreign_keys=on",
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)
	db.SetMaxIdleConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	schema, err := os.ReadFile(
		"../database/schema/003_analytics.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatalf("failed to apply schema: %v", err)
	}

	return db
}

func mustRecord(
	t *testing.T,
	db *sql.DB,
	event model.AnalyticsEventInput,
	now int64,
) {
	t.Helper()

	err := recordEventAt(
		context.Background(),
		db,
		event,
		now,
	)

	if err != nil {
		t.Fatalf("failed to record event: %v", err)
	}
}

func assertInt(
	t *testing.T,
	db *sql.DB,
	want int64,
	query string,
	args ...any,
) {
	t.Helper()

	var got int64

	err := db.QueryRow(
		query,
		args...,
	).Scan(&got)

	if err != nil {
		t.Fatal(err)
	}

	if got != want {
		t.Fatalf(
			"expected %d, got %d; query: %s",
			want,
			got,
			query,
		)
	}
}

func TestRecordEventNewVisitor(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_visitors")

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_sessions")

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events")

	assertInt(t, db, testTimestamp, `
		SELECT first_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	assertInt(t, db, testTimestamp, `
		SELECT created_at
		FROM analytics_events
		WHERE id = ?
	`, event.ID)
}

func TestRecordEventDuplicate(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)
	mustRecord(t, db, event, testTimestamp+10)

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events")

	// Retrying an event must not refresh activity.
	assertInt(t, db, testTimestamp, `
		SELECT last_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	assertInt(t, db, testTimestamp, `
		SELECT last_seen_at
		FROM analytics_sessions
		WHERE id = ?
	`, event.SessionID)
}

func TestRecordEventConflict(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	event.Category = model.AudienceFinance

	err := recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp+10,
	)

	if !errors.Is(err, ErrEventConflict) {
		t.Fatalf("expected ErrEventConflict, got %v", err)
	}

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events")
}

func TestRecordEventReturningVisitor(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	event.ID = secondEventID
	event.SessionID = secondSessionID

	returnTime := testTimestamp + 86400

	mustRecord(t, db, event, returnTime)

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_visitors")

	assertInt(t, db, 2,
		"SELECT COUNT(*) FROM analytics_sessions")

	assertInt(t, db, 2,
		"SELECT COUNT(*) FROM analytics_events")

	assertInt(t, db, testTimestamp, `
		SELECT first_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	assertInt(t, db, returnTime, `
		SELECT last_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)
}

func TestRecordEventSessionOwnership(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	event.ID = secondEventID
	event.VisitorID = secondVisitorID

	err := recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp+10,
	)

	if !errors.Is(err, ErrSessionConflict) {
		t.Fatalf(
			"expected ErrSessionConflict, got %v",
			err,
		)
	}

	// The rejected visitor must not remain in the DB.
	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_visitors")

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events")
}

func TestRecordEventSessionExpiration(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	timeout := int64(SessionTimeout / time.Second)

	event.ID = secondEventID

	err := recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp+timeout,
	)

	if !errors.Is(err, ErrSessionExpired) {
		t.Fatalf(
			"expected ErrSessionExpired, got %v",
			err,
		)
	}

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events")

	assertInt(t, db, testTimestamp, `
		SELECT last_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	// A new session should be accepted.
	event.SessionID = secondSessionID

	mustRecord(
		t,
		db,
		event,
		testTimestamp+timeout,
	)

	assertInt(t, db, 2,
		"SELECT COUNT(*) FROM analytics_sessions")
}

func TestRecordEventHeartbeat(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	event.ID = secondEventID
	event.EventType = model.AnalyticsHeartbeat
	event.Category = ""

	now := testTimestamp + 30

	mustRecord(t, db, event, now)

	assertInt(t, db, now, `
		SELECT last_seen_at
		FROM analytics_sessions
		WHERE id = ?
	`, event.SessionID)

	assertInt(t, db, now, `
		SELECT last_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	assertInt(t, db, 1, `
		SELECT COUNT(*)
		FROM analytics_events
		WHERE event_type = 'page_view'
	`)

	assertInt(t, db, 1, `
		SELECT COUNT(*)
		FROM analytics_events
		WHERE event_type = 'heartbeat'
	`)
}

func TestRecordEventHeartbeatWithoutSession(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	event.EventType = model.AnalyticsHeartbeat
	event.Category = ""

	err := recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp,
	)

	if !errors.Is(err, ErrSessionExpired) {
		t.Fatalf(
			"expected ErrSessionExpired, got %v",
			err,
		)
	}

	assertInt(t, db, 0,
		"SELECT COUNT(*) FROM analytics_visitors")

	assertInt(t, db, 0,
		"SELECT COUNT(*) FROM analytics_sessions")

	assertInt(t, db, 0,
		"SELECT COUNT(*) FROM analytics_events")
}

func TestRecordEventDuplicateSessionStart(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	event.EventType = model.AnalyticsSessionStart
	event.Category = ""

	mustRecord(t, db, event, testTimestamp)

	// Same event ID: legitimate retry.
	mustRecord(t, db, event, testTimestamp+5)

	// Different event ID: conflicting session start.
	event.ID = secondEventID

	err := recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp+10,
	)

	if !errors.Is(err, ErrEventConflict) {
		t.Fatalf(
			"expected ErrEventConflict, got %v",
			err,
		)
	}

	assertInt(t, db, 1, `
		SELECT COUNT(*)
		FROM analytics_events
		WHERE event_type = 'session_start'
	`)

	assertInt(t, db, testTimestamp, `
		SELECT last_seen_at
		FROM analytics_sessions
		WHERE id = ?
	`, event.SessionID)
}

func TestRecordEventLinkClick(t *testing.T) {

	db := newTestDB(t)
	event := validLinkClick()

	event.ArticleURL = "https://example.com/article?utm_source=test"

	mustRecord(t, db, event, testTimestamp)

	var articleURL string
	var source string

	err := db.QueryRow(`
		SELECT article_url, source
		FROM analytics_events
		WHERE id = ?
	`, event.ID).Scan(
		&articleURL,
		&source,
	)

	if err != nil {
		t.Fatal(err)
	}

	if articleURL != "https://example.com/article" {
		t.Fatalf("URL was not sanitized: %s", articleURL)
	}

	if source != event.Source {
		t.Fatalf("unexpected source: %s", source)
	}
}

func TestRecordEventRollback(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	// Force SQLite to reject the final event insert.
	_, err := db.Exec(`
		CREATE TRIGGER reject_event_insert
		BEFORE INSERT ON analytics_events
		BEGIN
			SELECT RAISE(ABORT, 'test write failure');
		END;
	`)

	if err != nil {
		t.Fatal(err)
	}

	event.ID = secondEventID

	err = recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp+60,
	)

	if err == nil {
		t.Fatal("expected database write failure")
	}

	// Previous visitor updates must be rolled back.
	assertInt(t, db, testTimestamp, `
		SELECT last_seen_at
		FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	// Previous session updates must also be rolled back.
	assertInt(t, db, testTimestamp, `
		SELECT last_seen_at
		FROM analytics_sessions
		WHERE id = ?
	`, event.SessionID)

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events")

	// A completely new visitor must also be rolled back.
	event.ID = thirdEventID
	event.VisitorID = secondVisitorID
	event.SessionID = secondSessionID

	err = recordEventAt(
		context.Background(),
		db,
		event,
		testTimestamp+60,
	)

	if err == nil {
		t.Fatal("expected database write failure")
	}

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_visitors")

	assertInt(t, db, 1,
		"SELECT COUNT(*) FROM analytics_sessions")
}

func TestAnalyticsCascadeDelete(t *testing.T) {

	db := newTestDB(t)
	event := validPageView()

	mustRecord(t, db, event, testTimestamp)

	_, err := db.Exec(`
		DELETE FROM analytics_visitors
		WHERE id = ?
	`, event.VisitorID)

	if err != nil {
		t.Fatal(err)
	}

	assertInt(t, db, 0,
		"SELECT COUNT(*) FROM analytics_visitors")

	assertInt(t, db, 0,
		"SELECT COUNT(*) FROM analytics_sessions")

	assertInt(t, db, 0,
		"SELECT COUNT(*) FROM analytics_events")
}
