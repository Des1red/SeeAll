package analytics

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"SeeAll/internal/model"
)

const SessionTimeout = 30 * time.Minute
const ActiveVisitorTimeout = 5 * time.Minute

func touchSession(
	ctx context.Context,
	tx *sql.Tx,
	event model.AnalyticsEventInput,
	now int64,
) error {

	var owner string
	var lastSeen int64

	err := tx.QueryRowContext(ctx, `
		SELECT
			visitor_id,
			last_seen_at
		FROM analytics_sessions
		WHERE id = ?
	`,
		event.SessionID,
	).Scan(
		&owner,
		&lastSeen,
	)

	if errors.Is(err, sql.ErrNoRows) {

		// A heartbeat must belong to an existing session.
		if event.EventType == model.AnalyticsHeartbeat {
			return ErrSessionExpired
		}

		_, err = tx.ExecContext(ctx, `
			INSERT INTO analytics_sessions (
				id,
				visitor_id,
				started_at,
				last_seen_at
			)
			VALUES (?, ?, ?, ?)
		`,
			event.SessionID,
			event.VisitorID,
			now,
			now,
		)

		return err
	}

	if err != nil {
		return err
	}

	if owner != event.VisitorID {
		return ErrSessionConflict
	}

	if now-lastSeen >= int64(SessionTimeout/time.Second) {
		return ErrSessionExpired
	}

	_, err = tx.ExecContext(ctx, `
		UPDATE analytics_sessions
		SET last_seen_at = MAX(last_seen_at, ?)
		WHERE id = ?
		AND visitor_id = ?
	`,
		now,
		event.SessionID,
		event.VisitorID,
	)

	return err
}
