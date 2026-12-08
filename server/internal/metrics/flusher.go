package metrics

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"sync"
	"time"

	"SeeAll/internal/database"
)

const (
	flushInterval = 10 * time.Second
	flushTimeout  = 5 * time.Second
)

var flusherOnce sync.Once

func StartFlusher() {

	flusherOnce.Do(func() {

		go func() {

			ticker := time.NewTicker(
				flushInterval,
			)

			defer ticker.Stop()

			for range ticker.C {

				ctx, cancel := context.WithTimeout(
					context.Background(),
					flushTimeout,
				)

				err := Flush(ctx)

				cancel()

				if err != nil {

					log.Printf(
						"metrics flush failed; batch restored: %v",
						err,
					)
				}
			}
		}()
	})
}

func Flush(ctx context.Context) error {

	return pending.flush(
		ctx,
		database.DB,
	)
}

func (a *accumulator) flush(
	ctx context.Context,
	db *sql.DB,
) error {

	// Prevent concurrent flushes.
	a.flushMu.Lock()
	defer a.flushMu.Unlock()

	snapshot := a.drain()

	if snapshot.empty() {
		return nil
	}

	if err := persistBatch(
		ctx,
		db,
		snapshot,
	); err != nil {

		a.restore(snapshot)

		return err
	}

	return nil
}

func persistBatch(
	ctx context.Context,
	db *sql.DB,
	snapshot batch,
) error {

	if db == nil {
		return errors.New("metrics database unavailable")
	}

	tx, err := db.BeginTx(ctx, nil)

	if err != nil {
		return fmt.Errorf(
			"begin metrics transaction: %w",
			err,
		)
	}

	defer tx.Rollback()

	for endpoint, count := range snapshot.Endpoints {

		if count == 0 {
			continue
		}

		_, err := tx.ExecContext(ctx, `
			INSERT INTO endpoint_visits (
				endpoint,
				visits
			)

			VALUES (?, ?)

			ON CONFLICT(endpoint)
			DO UPDATE SET
				visits = visits + excluded.visits
		`,
			endpoint,
			count,
		)

		if err != nil {

			return fmt.Errorf(
				"persist endpoint metrics: %w",
				err,
			)
		}
	}

	if snapshot.Total > 0 {

		result, err := tx.ExecContext(ctx, `
			UPDATE totals

			SET total_visits =
				total_visits + ?

			WHERE id = 1
		`,
			snapshot.Total,
		)

		if err != nil {

			return fmt.Errorf(
				"persist total visits: %w",
				err,
			)
		}

		affected, err := result.RowsAffected()

		if err != nil {
			return err
		}

		if affected != 1 {

			return errors.New(
				"metrics totals row is missing",
			)
		}
	}

	for visitor := range snapshot.Visitors {

		_, err := tx.ExecContext(ctx, `
			INSERT INTO visitors_daily (
				day,
				ip_hash
			)

			VALUES (?, ?)

			ON CONFLICT(day, ip_hash)
			DO NOTHING
		`,
			visitor.Day,
			visitor.Hash,
		)

		if err != nil {

			return fmt.Errorf(
				"persist daily visitors: %w",
				err,
			)
		}
	}

	if err := tx.Commit(); err != nil {

		return fmt.Errorf(
			"commit metrics transaction: %w",
			err,
		)
	}
	if snapshot.DroppedVisitors > 0 {

		log.Printf(
			"metrics visitor buffer saturated; "+
				"%d visitor observations omitted",
			snapshot.DroppedVisitors,
		)
	}

	return nil
}
