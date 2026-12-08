package metrics

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"testing"
	"time"

	_ "github.com/mattn/go-sqlite3"
)

func newMetricsTestDB(t *testing.T) *sql.DB {

	t.Helper()

	path := filepath.Join(
		t.TempDir(),
		"metrics.db",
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
		"../database/schema/002_metrics.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	return db
}

func assertMetric(
	t *testing.T,
	db *sql.DB,
	expected int64,
	query string,
	args ...any,
) {

	t.Helper()

	var actual int64

	err := db.QueryRow(
		query,
		args...,
	).Scan(&actual)

	if err != nil {
		t.Fatal(err)
	}

	if actual != expected {

		t.Fatalf(
			"expected %d, got %d; query: %s",
			expected,
			actual,
			query,
		)
	}
}

func TestFlushSuccess(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	a.record("/news/tech", "visitor-a", now)
	a.record("/news/tech", "visitor-a", now)
	a.record("/news/daily", "visitor-b", now)

	if err := a.flush(
		context.Background(),
		db,
	); err != nil {

		t.Fatal(err)
	}

	assertMetric(t, db, 3, `
		SELECT total_visits
		FROM totals
		WHERE id = 1
	`)

	assertMetric(t, db, 2, `
		SELECT visits
		FROM endpoint_visits
		WHERE endpoint = '/news/tech'
	`)

	assertMetric(t, db, 2, `
		SELECT COUNT(*)
		FROM visitors_daily
	`)

	if !a.drain().empty() {
		t.Fatal("successful flush left pending metrics")
	}
}

func TestFlushRepeated(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	ctx := context.Background()

	a.record("/news/tech", "visitor-a", now)

	if err := a.flush(ctx, db); err != nil {
		t.Fatal(err)
	}

	// Empty flush must not duplicate existing data.
	if err := a.flush(ctx, db); err != nil {
		t.Fatal(err)
	}

	a.record("/news/tech", "visitor-a", now)
	a.record("/news/tech", "visitor-b", now)

	if err := a.flush(ctx, db); err != nil {
		t.Fatal(err)
	}

	assertMetric(t, db, 3, `
		SELECT total_visits
		FROM totals
		WHERE id = 1
	`)

	assertMetric(t, db, 3, `
		SELECT visits
		FROM endpoint_visits
		WHERE endpoint = '/news/tech'
	`)

	assertMetric(t, db, 2, `
		SELECT COUNT(*)
		FROM visitors_daily
	`)
}

func TestFlushBeginFailure(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	a.record("/news/tech", "visitor-a", now)

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}

	err := a.flush(
		context.Background(),
		db,
	)

	if err == nil {
		t.Fatal("expected transaction begin failure")
	}

	snapshot := a.drain()

	if snapshot.Total != 1 {
		t.Fatal("failed transaction lost request count")
	}

	if snapshot.Endpoints["/news/tech"] != 1 {
		t.Fatal("failed transaction lost endpoint count")
	}

	if len(snapshot.Visitors) != 1 {
		t.Fatal("failed transaction lost visitor record")
	}
}

func TestFlushRollbackAndRecovery(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	ctx := context.Background()

	a.record("/news/tech", "visitor-a", now)
	a.record("/news/daily", "visitor-b", now)

	// Fail the last stage of the transaction,
	// after endpoint and total updates.
	_, err := db.Exec(`
		CREATE TRIGGER reject_visitor_insert

		BEFORE INSERT ON visitors_daily

		BEGIN
			SELECT RAISE(
				ABORT,
				'test visitor write failure'
			);
		END;
	`)

	if err != nil {
		t.Fatal(err)
	}

	if err := a.flush(ctx, db); err == nil {
		t.Fatal("expected database write failure")
	}

	// All previous SQL operations must roll back.
	assertMetric(t, db, 0, `
		SELECT total_visits
		FROM totals
		WHERE id = 1
	`)

	assertMetric(t, db, 0, `
		SELECT COUNT(*)
		FROM endpoint_visits
	`)

	assertMetric(t, db, 0, `
		SELECT COUNT(*)
		FROM visitors_daily
	`)

	// Additional request arrives before recovery.
	a.record("/news/tech", "visitor-c", now)

	_, err = db.Exec(`
		DROP TRIGGER reject_visitor_insert
	`)

	if err != nil {
		t.Fatal(err)
	}

	if err := a.flush(ctx, db); err != nil {
		t.Fatal(err)
	}

	assertMetric(t, db, 3, `
		SELECT total_visits
		FROM totals
		WHERE id = 1
	`)

	assertMetric(t, db, 2, `
		SELECT visits
		FROM endpoint_visits
		WHERE endpoint = '/news/tech'
	`)

	assertMetric(t, db, 1, `
		SELECT visits
		FROM endpoint_visits
		WHERE endpoint = '/news/daily'
	`)

	assertMetric(t, db, 3, `
		SELECT COUNT(*)
		FROM visitors_daily
	`)

	if !a.drain().empty() {
		t.Fatal("recovered batch was not cleared")
	}
}

func TestFlushMissingTotalsRow(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	now := time.Unix(1700000000, 0)

	_, err := db.Exec(`
		DELETE FROM totals
		WHERE id = 1
	`)

	if err != nil {
		t.Fatal(err)
	}

	a.record("/news/tech", "visitor-a", now)

	err = a.flush(
		context.Background(),
		db,
	)

	if err == nil {
		t.Fatal("missing totals row was silently ignored")
	}

	assertMetric(t, db, 0, `
		SELECT COUNT(*)
		FROM endpoint_visits
	`)

	snapshot := a.drain()

	if snapshot.Total != 1 {
		t.Fatal("failed batch was not restored")
	}
}

func TestFlushPreservesRequestDate(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	before := time.Date(
		2026, 12, 8,
		23, 59, 59, 0,
		time.UTC,
	)

	after := before.Add(time.Second)

	a.record("/news/tech", "visitor-a", before)
	a.record("/news/tech", "visitor-a", after)

	if err := a.flush(
		context.Background(),
		db,
	); err != nil {

		t.Fatal(err)
	}

	assertMetric(t, db, 1, `
		SELECT COUNT(*)
		FROM visitors_daily
		WHERE day = '2026-12-08'
	`)

	assertMetric(t, db, 1, `
		SELECT COUNT(*)
		FROM visitors_daily
		WHERE day = '2026-12-09'
	`)
}

func TestFlushCancelledContext(t *testing.T) {

	db := newMetricsTestDB(t)

	a := newAccumulator()

	a.record(
		"/news/tech",
		"visitor-a",
		time.Unix(1700000000, 0),
	)

	ctx, cancel := context.WithCancel(
		context.Background(),
	)

	cancel()

	if err := a.flush(ctx, db); err == nil {
		t.Fatal("expected cancelled flush to fail")
	}

	// A later flush must recover the same data.
	if err := a.flush(
		context.Background(),
		db,
	); err != nil {

		t.Fatal(err)
	}

	assertMetric(t, db, 1, `
		SELECT total_visits
		FROM totals
		WHERE id = 1
	`)
}
