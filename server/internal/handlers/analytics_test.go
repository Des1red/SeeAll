package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"SeeAll/internal/analytics"
	"SeeAll/internal/database"
	"SeeAll/internal/model"

	_ "github.com/mattn/go-sqlite3"
)

const testOrigin = "https://seeall.example.com"

const validAnalyticsJSON = `{
	"id": "11111111-1111-4111-8111-111111111111",
	"visitor_id": "22222222-2222-4222-8222-222222222222",
	"session_id": "33333333-3333-4333-8333-333333333333",
	"event_type": "page_view",
	"category": "tech"
}`

func setupAnalyticsDB(t *testing.T) *sql.DB {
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

	previousDB := database.DB

	t.Cleanup(func() {
		database.DB = previousDB
		db.Close()
	})

	schema, err := os.ReadFile(
		"../database/schema/003_analytics.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	database.DB = db

	return db
}

func TestAnalyticsHandler(t *testing.T) {

	db := setupAnalyticsDB(t)

	runtime := model.Runtime{
		Dev:        true,
		DevOrigin:  "http://localhost:5173",
		ProdOrigin: testOrigin,
	}

	handler := AnalyticsEvent(runtime)

	tests := []struct {
		name        string
		method      string
		origin      string
		contentType string
		body        string
		wantStatus  int
		wantError   string
	}{
		{
			name:        "valid event",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body:        validAnalyticsJSON,
			wantStatus:  http.StatusNoContent,
		},
		{
			name:        "duplicate event",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body:        validAnalyticsJSON,
			wantStatus:  http.StatusNoContent,
		},
		{
			name:        "development origin",
			method:      http.MethodPost,
			origin:      "http://localhost:5173",
			contentType: "application/json",
			body:        validAnalyticsJSON,
			wantStatus:  http.StatusNoContent,
		},
		{
			name:        "unsupported method",
			method:      http.MethodGet,
			origin:      testOrigin,
			contentType: "application/json",
			wantStatus:  http.StatusMethodNotAllowed,
			wantError:   "method_not_allowed",
		},
		{
			name:        "missing origin",
			method:      http.MethodPost,
			contentType: "application/json",
			body:        validAnalyticsJSON,
			wantStatus:  http.StatusForbidden,
			wantError:   "origin_not_allowed",
		},
		{
			name:        "invalid origin",
			method:      http.MethodPost,
			origin:      "https://invalid.example.com",
			contentType: "application/json",
			body:        validAnalyticsJSON,
			wantStatus:  http.StatusForbidden,
			wantError:   "origin_not_allowed",
		},
		{
			name:        "invalid content type",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "text/plain",
			body:        validAnalyticsJSON,
			wantStatus:  http.StatusUnsupportedMediaType,
			wantError:   "invalid_content_type",
		},
		{
			name:        "malformed JSON",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body:        `{"id":`,
			wantStatus:  http.StatusBadRequest,
			wantError:   "invalid_json",
		},
		{
			name:        "unknown JSON field",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body:        `{"unknown_field": true}`,
			wantStatus:  http.StatusBadRequest,
			wantError:   "invalid_json",
		},
		{
			name:        "multiple JSON objects",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body:        validAnalyticsJSON + `{}`,
			wantStatus:  http.StatusBadRequest,
			wantError:   "invalid_json",
		},
		{
			name:        "invalid event",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body:        `{}`,
			wantStatus:  http.StatusBadRequest,
			wantError:   "invalid_event",
		},
		{
			name:        "event conflict",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body: strings.Replace(
				validAnalyticsJSON,
				`"tech"`,
				`"finance"`,
				1,
			),
			wantStatus: http.StatusConflict,
			wantError:  "event_conflict",
		},
		{
			name:        "oversized payload",
			method:      http.MethodPost,
			origin:      testOrigin,
			contentType: "application/json",
			body: `{"id":"` +
				strings.Repeat("a", maxAnalyticsBody+1) +
				`"}`,
			wantStatus: http.StatusRequestEntityTooLarge,
			wantError:  "payload_too_large",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			req := httptest.NewRequest(
				tt.method,
				"/analytics/event",
				strings.NewReader(tt.body),
			)

			req.Header.Set("Origin", tt.origin)
			req.Header.Set(
				"Content-Type",
				tt.contentType,
			)

			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, req)

			if recorder.Code != tt.wantStatus {
				t.Fatalf(
					"expected status %d, got %d: %s",
					tt.wantStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if tt.wantError != "" {
				var response map[string]string

				err := json.Unmarshal(
					recorder.Body.Bytes(),
					&response,
				)

				if err != nil {
					t.Fatal(err)
				}

				if response["error"] != tt.wantError {
					t.Fatalf(
						"expected error %q, got %q",
						tt.wantError,
						response["error"],
					)
				}
			}

			if recorder.Header().Get("Cache-Control") != "no-store" {
				t.Fatal("missing no-store cache header")
			}
		})
	}

	// All valid requests submitted the same event ID.
	// Only one event should exist.
	var count int

	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM analytics_events
	`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {
		t.Fatalf("expected 1 event, got %d", count)
	}
}

func TestAnalyticsProductionOrigin(t *testing.T) {

	runtime := model.Runtime{
		Dev:        false,
		DevOrigin:  "http://localhost:5173",
		ProdOrigin: testOrigin,
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/analytics/event",
		nil,
	)

	req.Header.Set(
		"Origin",
		"http://localhost:5173",
	)

	if analyticsOriginAllowed(runtime, req) {
		t.Fatal("development origin allowed in production")
	}

	req.Header.Set("Origin", testOrigin)

	if !analyticsOriginAllowed(runtime, req) {
		t.Fatal("production origin rejected")
	}
}

func TestAnalyticsDatabaseFailure(t *testing.T) {

	db := setupAnalyticsDB(t)

	_, err := db.Exec("DROP TABLE analytics_events")

	if err != nil {
		t.Fatal(err)
	}

	handler := AnalyticsEvent(model.Runtime{
		ProdOrigin: testOrigin,
	})

	req := httptest.NewRequest(
		http.MethodPost,
		"/analytics/event",
		strings.NewReader(validAnalyticsJSON),
	)

	req.Header.Set("Origin", testOrigin)
	req.Header.Set("Content-Type", "application/json")

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf(
			"expected 500, got %d",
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

	if response["error"] != "analytics_failed" {
		t.Fatalf("unexpected response: %v", response)
	}
}

func TestAnalyticsConfig(t *testing.T) {

	tests := []struct {
		name    string
		runtime model.Runtime
		base    string
	}{
		{
			name: "development config",
			runtime: model.Runtime{
				Dev:    true,
				APIDev: "http://localhost:8080/",
			},
			base: "http://localhost:8080",
		},
		{
			name: "production config",
			runtime: model.Runtime{
				APIProd: "https://seeall.example.com",
			},
			base: "https://seeall.example.com",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			handler := ConfigHandler(tt.runtime)

			req := httptest.NewRequest(
				http.MethodGet,
				"/config",
				nil,
			)

			recorder := httptest.NewRecorder()

			handler.ServeHTTP(recorder, req)

			if recorder.Code != http.StatusOK {
				t.Fatalf(
					"expected 200, got %d",
					recorder.Code,
				)
			}

			var config Config

			if err := json.Unmarshal(
				recorder.Body.Bytes(),
				&config,
			); err != nil {
				t.Fatal(err)
			}

			if config.API != tt.base+"/news" {
				t.Fatalf("incorrect API URL: %s", config.API)
			}

			if config.Analytics != tt.base+"/analytics/event" {
				t.Fatalf(
					"incorrect analytics URL: %s",
					config.Analytics,
				)
			}
		})
	}
}

func TestAnalyticsVisitorRateLimit(t *testing.T) {

	db := setupAnalyticsDB(t)

	now := time.Now()

	handler := analyticsEventHandler(
		model.Runtime{
			ProdOrigin: testOrigin,
		},

		analytics.NewLimiter(),

		func() time.Time {
			return now
		},
	)

	send := func() *httptest.ResponseRecorder {

		req := httptest.NewRequest(
			http.MethodPost,
			"/analytics/event",
			strings.NewReader(validAnalyticsJSON),
		)

		req.Header.Set("Origin", testOrigin)

		req.Header.Set(
			"Content-Type",
			"application/json",
		)

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, req)

		return recorder
	}

	// The first 12 requests should be accepted.
	for i := 0; i < 12; i++ {

		recorder := send()

		if recorder.Code != http.StatusNoContent {

			t.Fatalf(
				"request %d: expected 204, got %d",
				i,
				recorder.Code,
			)
		}
	}

	// The next request must be throttled.
	recorder := send()

	if recorder.Code != http.StatusTooManyRequests {

		t.Fatalf(
			"expected 429, got %d",
			recorder.Code,
		)
	}

	if recorder.Header().Get("Retry-After") != "2" {
		t.Fatal("missing Retry-After header")
	}

	var response map[string]string

	if err := json.Unmarshal(
		recorder.Body.Bytes(),
		&response,
	); err != nil {
		t.Fatal(err)
	}

	if response["error"] != "rate_limited" {
		t.Fatalf("unexpected response: %v", response)
	}

	// Refill one visitor token.
	now = now.Add(2 * time.Second)

	recorder = send()

	if recorder.Code != http.StatusNoContent {

		t.Fatalf(
			"expected 204 after refill, got %d",
			recorder.Code,
		)
	}

	// Identical requests must remain idempotent.
	var count int

	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM analytics_events
	`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 1 {

		t.Fatalf(
			"expected one persisted event, got %d",
			count,
		)
	}
}

func TestAnalyticsGlobalRateLimit(t *testing.T) {

	db := setupAnalyticsDB(t)

	now := time.Now()

	handler := analyticsEventHandler(
		model.Runtime{
			ProdOrigin: testOrigin,
		},

		analytics.NewLimiter(),

		func() time.Time {
			return now
		},
	)

	send := func(body string) *httptest.ResponseRecorder {

		req := httptest.NewRequest(
			http.MethodPost,
			"/analytics/event",
			strings.NewReader(body),
		)

		req.Header.Set("Origin", testOrigin)

		req.Header.Set(
			"Content-Type",
			"application/json",
		)

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, req)

		return recorder
	}

	// Malformed requests should also consume global tokens.
	for i := 0; i < 60; i++ {

		recorder := send(`{"id":`)

		if recorder.Code != http.StatusBadRequest {

			t.Fatalf(
				"request %d: expected 400, got %d",
				i,
				recorder.Code,
			)
		}
	}

	// Even a valid request should now be throttled.
	recorder := send(validAnalyticsJSON)

	if recorder.Code != http.StatusTooManyRequests {

		t.Fatalf(
			"expected 429, got %d",
			recorder.Code,
		)
	}

	var count int

	err := db.QueryRow(`
		SELECT COUNT(*)
		FROM analytics_events
	`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatal("throttled request reached the database")
	}

	// Allow the global bucket to refill.
	now = now.Add(time.Second)

	recorder = send(validAnalyticsJSON)

	if recorder.Code != http.StatusNoContent {

		t.Fatalf(
			"expected 204 after refill, got %d",
			recorder.Code,
		)
	}
}
