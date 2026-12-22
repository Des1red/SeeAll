package handlers

import (
	"SeeAll/internal/model"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

func TestAdminStats(t *testing.T) {

	db := setupAnalyticsDB(t)

	// Load the existing technical metrics schema.
	schema, err := os.ReadFile(
		"../database/schema/002_metrics.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	_, err = db.Exec(`
		UPDATE totals
		SET total_visits = 100
		WHERE id = 1;

		INSERT INTO endpoint_visits (
			endpoint,
			visits
		)
		VALUES ('/news/tech', 75);
	`)

	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name       string
		method     string
		query      string
		wantStatus int
	}{
		{
			"default period",
			http.MethodGet,
			"",
			http.StatusOK,
		},
		{
			"daily statistics",
			http.MethodGet,
			"?period=day",
			http.StatusOK,
		},
		{
			"monthly statistics",
			http.MethodGet,
			"?period=month",
			http.StatusOK,
		},
		{
			"yearly statistics",
			http.MethodGet,
			"?period=year",
			http.StatusOK,
		},
		{
			"all-time statistics",
			http.MethodGet,
			"?period=all",
			http.StatusOK,
		},
		{
			"custom statistics",
			http.MethodGet,
			"?period=custom&from=2024-01-01&to=2024-01-07",
			http.StatusOK,
		},
		{
			"invalid period",
			http.MethodGet,
			"?period=invalid",
			http.StatusBadRequest,
		},
		{
			"unsupported method",
			http.MethodPost,
			"",
			http.StatusMethodNotAllowed,
		},
	}

	for _, tt := range tests {

		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(
				tt.method,
				"/admin/api/stats"+tt.query,
				nil,
			)

			recorder := httptest.NewRecorder()

			AdminStats(recorder, req)

			if recorder.Code != tt.wantStatus {
				t.Fatalf(
					"expected %d, got %d: %s",
					tt.wantStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if recorder.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing cache protection")
			}

			if tt.wantStatus != http.StatusOK {
				return
			}

			var response AdminStatsResponse

			err := json.Unmarshal(
				recorder.Body.Bytes(),
				&response,
			)

			if err != nil {
				t.Fatal(err)
			}

			// Existing metrics remain compatible.
			if response.TotalVisits != 100 {
				t.Fatal("legacy total visits changed")
			}

			if response.Endpoints["/news/tech"] != 75 {
				t.Fatal("legacy endpoint visits changed")
			}

			// API requests must not count as page views.
			if response.Analytics.Summary.PageViews != 0 {
				t.Fatal("API requests inflated page views")
			}

			if got, want := len(
				response.Analytics.Categories,
			), model.AudienceCategoryCount; got != want {

				t.Fatalf(
					"expected %d analytics categories, got %d",
					want,
					got,
				)
			}

			if response.Analytics.Period.Timezone != "Europe/Athens" {
				t.Fatal("incorrect analytics timezone")
			}
		})
	}
}

func TestAdminStatsDatabaseFailure(t *testing.T) {

	db := setupAnalyticsDB(t)

	_, err := db.Exec(
		"DROP TABLE analytics_events",
	)

	if err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(
		http.MethodGet,
		"/admin/api/stats",
		nil,
	)

	recorder := httptest.NewRecorder()

	AdminStats(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected status 500, got %d",
			recorder.Code,
		)
	}

	var response map[string]string

	if err := json.Unmarshal(
		recorder.Body.Bytes(),
		&response,
	); err != nil {
		t.Fatal(err)
	}

	if response["error"] != "stats_failed" {
		t.Fatalf("incorrect error response: %v", response)
	}
}
