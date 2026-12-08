package database

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"sync"
	"time"
)

const (
	AnalyticsRetention = 365 * 24 * time.Hour
	LegacyRetention    = 30 * 24 * time.Hour

	cleanupInterval = 24 * time.Hour
	cleanupTimeout  = 30 * time.Second
)

var cleanupOnce sync.Once

func StartCleanup() {

	cleanupOnce.Do(func() {

		go func() {

			runCleanup()

			ticker := time.NewTicker(cleanupInterval)
			defer ticker.Stop()

			for range ticker.C {
				runCleanup()
			}
		}()
	})
}

func runCleanup() {

	ctx, cancel := context.WithTimeout(
		context.Background(),
		cleanupTimeout,
	)

	defer cancel()

	if err := cleanupAt(ctx, DB, time.Now()); err != nil {
		log.Printf("database cleanup failed: %v", err)
		return
	}

	log.Print("database cleanup completed")
}

func cleanupAt(
	ctx context.Context,
	db *sql.DB,
	now time.Time,
) error {

	analyticsCutoff := now.Add(
		-AnalyticsRetention,
	).Unix()

	legacyCutoff := now.UTC().Add(
		-LegacyRetention,
	).Format("2006-01-02")

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return err
	}

	defer tx.Rollback()

	queries := []struct {
		name  string
		query string
		args  []any
	}{
		{
			name: "expired tokens",

			query: `
				DELETE FROM tokens
				WHERE expires_at <= ?
			`,

			args: []any{now.Unix()},
		},
		{
			name: "expired analytics events",

			query: `
				DELETE FROM analytics_events
				WHERE created_at < ?
			`,

			args: []any{analyticsCutoff},
		},
		{
			name: "empty sessions",

			query: `
				DELETE FROM analytics_sessions

				WHERE NOT EXISTS (
					SELECT 1
					FROM analytics_events e
					WHERE e.session_id = analytics_sessions.id
				)
			`,
		},
		{
			name: "inactive visitors",

			query: `
				DELETE FROM analytics_visitors

				WHERE NOT EXISTS (
					SELECT 1
					FROM analytics_sessions s
					WHERE s.visitor_id = analytics_visitors.id
				)
			`,
		},
		{
			name: "expired legacy visitor hashes",

			query: `
				DELETE FROM visitors_daily
				WHERE day < ?
			`,

			args: []any{legacyCutoff},
		},
	}

	for _, item := range queries {

		_, err := tx.ExecContext(
			ctx,
			item.query,
			item.args...,
		)

		if err != nil {

			return fmt.Errorf(
				"cleanup %s: %w",
				item.name,
				err,
			)
		}
	}

	return tx.Commit()
}
