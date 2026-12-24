package handlers

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"time"

	"SeeAll/internal/analytics"
	"SeeAll/internal/database"
	"SeeAll/internal/metrics"
	"SeeAll/internal/model"
)

type AdminStatsResponse struct {
	ActiveConnections int64                `json:"active_connections"`
	TotalVisits       int64                `json:"total_visits"`
	UniqueToday       int64                `json:"unique_today"`
	Endpoints         map[string]int64     `json:"endpoints"`
	Analytics         model.AnalyticsStats `json:"analytics"`
}

func AdminStats(w http.ResponseWriter, r *http.Request) {

	w.Header().Set(
		"Cache-Control",
		"no-store",
	)

	if r.Method != http.MethodGet {

		w.Header().Set("Allow", http.MethodGet)

		writeJSONError(
			w,
			http.StatusMethodNotAllowed,
			"method_not_allowed",
		)

		return
	}

	ctx, cancel := context.WithTimeout(
		r.Context(),
		10*time.Second,
	)

	defer cancel()

	tx, err := database.DB.BeginTx(
		ctx,
		&sql.TxOptions{
			ReadOnly: true,
		},
	)

	if err != nil {
		statsFailure(w, err)
		return
	}

	defer tx.Rollback()

	now := time.Now()

	var response AdminStatsResponse

	response.Analytics, err = analytics.CollectStats(
		ctx,
		tx,
		r.URL.Query(),
		now,
	)

	if errors.Is(err, analytics.ErrInvalidPeriod) {

		writeJSONError(
			w,
			http.StatusBadRequest,
			"invalid_period",
		)

		return
	}

	if err != nil {
		statsFailure(w, err)
		return
	}

	if err := collectServerMetrics(
		ctx,
		tx,
		&response,
	); err != nil {
		statsFailure(w, err)
		return
	}

	if err := tx.Commit(); err != nil {
		statsFailure(w, err)
		return
	}

	response.ActiveConnections = metrics.Active()

	writeJSON(w, http.StatusOK, response)
}

func collectServerMetrics(
	ctx context.Context,
	tx *sql.Tx,
	response *AdminStatsResponse,
) error {

	response.Endpoints = make(map[string]int64)

	rows, err := tx.QueryContext(ctx, `
		SELECT
			endpoint,
			visits

		FROM endpoint_visits

		ORDER BY visits DESC
	`)

	if err != nil {
		return err
	}

	for rows.Next() {

		var endpoint string
		var count int64

		if err := rows.Scan(
			&endpoint,
			&count,
		); err != nil {

			rows.Close()

			return err
		}

		response.Endpoints[endpoint] = count
	}

	if err := rows.Err(); err != nil {

		rows.Close()

		return err
	}

	if err := rows.Close(); err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx, `
		SELECT total_visits

		FROM totals

		WHERE id = 1
	`).Scan(&response.TotalVisits)

	if err != nil {
		return err
	}

	err = tx.QueryRowContext(ctx, `
		SELECT COUNT(*)

		FROM visitors_daily

		WHERE day = date('now')
	`).Scan(&response.UniqueToday)

	return err
}

func statsFailure(
	w http.ResponseWriter,
	err error,
) {

	log.Printf("admin statistics failed: %v", err)

	writeJSONError(
		w,
		http.StatusInternalServerError,
		"stats_failed",
	)
}
