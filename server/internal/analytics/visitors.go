package analytics

import (
	"context"
	"database/sql"
)

func touchVisitor(
	ctx context.Context,
	tx *sql.Tx,
	visitorID string,
	now int64,
) error {

	_, err := tx.ExecContext(ctx, `
		INSERT INTO analytics_visitors (
			id,
			first_seen_at,
			last_seen_at
		)
		VALUES (?, ?, ?)

		ON CONFLICT(id)
		DO UPDATE SET
			last_seen_at = MAX(
				analytics_visitors.last_seen_at,
				excluded.last_seen_at
			)
	`,
		visitorID,
		now,
		now,
	)

	return err
}
