package analytics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"SeeAll/internal/model"
)

func RecordEvent(
	ctx context.Context,
	db *sql.DB,
	event model.AnalyticsEventInput,
) error {

	return recordEventAt(
		ctx,
		db,
		event,
		time.Now().UTC().Unix(),
	)
}

func recordEventAt(
	ctx context.Context,
	db *sql.DB,
	event model.AnalyticsEventInput,
	now int64,
) error {

	if err := ValidateEvent(&event); err != nil {
		return err
	}

	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}

	defer tx.Rollback()

	duplicate, err := checkDuplicate(ctx, tx, event)
	if err != nil {
		return err
	}

	if duplicate {
		return nil
	}

	if err := touchVisitor(
		ctx,
		tx,
		event.VisitorID,
		now,
	); err != nil {
		return err
	}

	if err := touchSession(
		ctx,
		tx,
		event,
		now,
	); err != nil {
		return err
	}

	if event.EventType == model.AnalyticsSessionStart {
		if err := checkSessionStart(
			ctx,
			tx,
			event.SessionID,
		); err != nil {
			return err
		}
	}

	_, err = tx.ExecContext(ctx, `
		INSERT INTO analytics_events (
			id,
			session_id,
			visitor_id,
			event_type,
			category,
			article_id,
			article_title,
			article_url,
			source,
			created_at
		)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		event.ID,
		event.SessionID,
		event.VisitorID,
		event.EventType,
		nullableString(event.Category),
		nullableString(event.ArticleID),
		nullableString(event.ArticleTitle),
		nullableString(event.ArticleURL),
		nullableString(event.Source),
		now,
	)

	if err != nil {
		return err
	}

	return tx.Commit()
}

func checkSessionStart(
	ctx context.Context,
	tx *sql.Tx,
	sessionID string,
) error {

	var exists int

	err := tx.QueryRowContext(ctx, `
		SELECT 1
		FROM analytics_events
		WHERE session_id = ?
		AND event_type = 'session_start'
		LIMIT 1
	`,
		sessionID,
	).Scan(&exists)

	if errors.Is(err, sql.ErrNoRows) {
		return nil
	}

	if err != nil {
		return err
	}

	return ErrEventConflict
}

func checkDuplicate(
	ctx context.Context,
	tx *sql.Tx,
	event model.AnalyticsEventInput,
) (bool, error) {

	var previous model.AnalyticsEventInput

	err := tx.QueryRowContext(ctx, `
		SELECT
			id,
			visitor_id,
			session_id,
			event_type,
			COALESCE(category, ''),
			COALESCE(article_id, ''),
			COALESCE(article_title, ''),
			COALESCE(article_url, ''),
			COALESCE(source, '')
		FROM analytics_events
		WHERE id = ?
	`,
		event.ID,
	).Scan(
		&previous.ID,
		&previous.VisitorID,
		&previous.SessionID,
		&previous.EventType,
		&previous.Category,
		&previous.ArticleID,
		&previous.ArticleTitle,
		&previous.ArticleURL,
		&previous.Source,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}

	if err != nil {
		return false, err
	}

	if previous != event {
		return false, ErrEventConflict
	}

	return true, nil
}

func nullableString(value string) any {
	if value == "" {
		return nil
	}

	return value
}
