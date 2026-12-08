package database

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func newCleanupTestDB(t *testing.T) *sql.DB {

	t.Helper()

	db, err := sql.Open(
		"sqlite3",
		filepath.Join(t.TempDir(), "cleanup.db")+
			"?_foreign_keys=on",
	)

	if err != nil {
		t.Fatal(err)
	}

	db.SetMaxOpenConns(1)

	t.Cleanup(func() {
		db.Close()
	})

	for _, name := range []string{
		"001_tokens.sql",
		"002_metrics.sql",
		"003_analytics.sql",
	} {

		content, err := os.ReadFile(
			filepath.Join("schema", name),
		)

		if err != nil {
			t.Fatal(err)
		}

		if _, err := db.Exec(string(content)); err != nil {
			t.Fatal(err)
		}
	}

	return db
}

func cleanupExec(
	t *testing.T,
	db *sql.DB,
	query string,
	args ...any,
) {

	t.Helper()

	if _, err := db.Exec(query, args...); err != nil {
		t.Fatal(err)
	}
}

func cleanupAssert(
	t *testing.T,
	db *sql.DB,
	expected int,
	query string,
) {

	t.Helper()

	var actual int

	if err := db.QueryRow(query).Scan(&actual); err != nil {
		t.Fatal(err)
	}

	if actual != expected {
		t.Fatalf(
			"expected %d, got %d: %s",
			expected, actual, query,
		)
	}
}

func TestCleanupRetention(t *testing.T) {

	db := newCleanupTestDB(t)

	now := time.Date(
		2026, 12, 8,
		12, 0, 0, 0,
		time.UTC,
	)

	cutoff := now.Add(-AnalyticsRetention).Unix()

	for _, item := range []struct {
		id string
		ts int64
	}{
		{"expired", cutoff - 1},
		{"boundary", cutoff},
		{"recent", now.Unix()},
	} {

		cleanupExec(t, db, `
			INSERT INTO analytics_visitors
				(id, first_seen_at, last_seen_at)
			VALUES (?, ?, ?)
		`, item.id, item.ts, item.ts)

		cleanupExec(t, db, `
			INSERT INTO analytics_sessions
				(id, visitor_id, started_at, last_seen_at)
			VALUES (?, ?, ?, ?)
		`, item.id, item.id, item.ts, item.ts)

		cleanupExec(t, db, `
			INSERT INTO analytics_events
				(id, session_id, visitor_id,
				 event_type, category, created_at)
			VALUES (?, ?, ?, 'page_view', 'tech', ?)
		`, item.id, item.id, item.id, item.ts)
	}

	cleanupExec(t, db, `
		INSERT INTO tokens
			(uuid, jti, token_type, expires_at)
		VALUES
			('old', 'old', 'access', ?),
			('valid', 'valid', 'access', ?)
	`, now.Unix(), now.Unix()+3600)

	cleanupExec(t, db, `
		INSERT INTO visitors_daily (day, ip_hash)
		VALUES (?, 'old'), (?, 'recent')
	`,
		now.AddDate(0, 0, -31).Format("2006-01-02"),
		now.Format("2006-01-02"),
	)

	cleanupExec(t, db, `
		UPDATE totals
		SET total_visits = 100
		WHERE id = 1
	`)

	// Running cleanup twice must be safe.
	for i := 0; i < 2; i++ {

		if err := cleanupAt(
			context.Background(),
			db,
			now,
		); err != nil {
			t.Fatal(err)
		}
	}

	cleanupAssert(t, db, 2,
		"SELECT COUNT(*) FROM analytics_events")

	cleanupAssert(t, db, 2,
		"SELECT COUNT(*) FROM analytics_sessions")

	cleanupAssert(t, db, 2,
		"SELECT COUNT(*) FROM analytics_visitors")

	cleanupAssert(t, db, 1,
		"SELECT COUNT(*) FROM tokens WHERE jti = 'valid'")

	cleanupAssert(t, db, 0,
		"SELECT COUNT(*) FROM tokens WHERE jti = 'old'")

	cleanupAssert(t, db, 1,
		"SELECT COUNT(*) FROM visitors_daily")

	cleanupAssert(t, db, 1,
		"SELECT COUNT(*) FROM analytics_events WHERE id = 'boundary'")

	cleanupAssert(t, db, 100,
		"SELECT total_visits FROM totals WHERE id = 1")
}

func TestCleanupRollback(t *testing.T) {

	db := newCleanupTestDB(t)

	now := time.Now()

	cleanupExec(t, db, `
		INSERT INTO tokens
			(uuid, jti, token_type, expires_at)
		VALUES ('old', 'old', 'access', ?)
	`, now.Unix()-1)

	// Force a failure after expired token deletion.
	cleanupExec(t, db, `
		DROP TABLE analytics_events
	`)

	if err := cleanupAt(
		context.Background(),
		db,
		now,
	); err == nil {

		t.Fatal("expected cleanup failure")
	}

	cleanupAssert(t, db, 1,
		"SELECT COUNT(*) FROM tokens WHERE jti = 'old'")
}
