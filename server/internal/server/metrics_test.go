package server

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"SeeAll/internal/metrics"
	"SeeAll/internal/model"
)

func TestShouldRecordMetrics(t *testing.T) {

	tests := []struct {
		method string
		path   string
		want   bool
	}{
		{"GET", "/news/daily", true},
		{"GET", "/news/tech", true},
		{"GET", "/news/greece", true},
		{"GET", "/news/general", true},
		{"GET", "/news/sports", true},
		{"GET", "/news/finance", true},

		{"GET", "/admin", false},
		{"GET", "/admin/api/stats", false},
		{"POST", "/admin/login", false},
		{"POST", "/admin/logout", false},

		{"GET", "/config", false},
		{"GET", "/ping", false},

		{"POST", "/analytics/event", false},

		{"OPTIONS", "/news/tech", false},

		{"GET", "/", false},
		{"GET", "/favicon.ico", false},

		{"GET", "/index.html", false},
		{"GET", "/style.css", false},
		{"GET", "/main.js", false},
		{"GET", "/image.png", false},
		{"GET", "/manifest.json", false},

		{"GET", "/unknown", true},
	}

	for _, tt := range tests {

		t.Run(
			tt.method+" "+tt.path,
			func(t *testing.T) {

				req := httptest.NewRequest(
					tt.method,
					tt.path,
					nil,
				)

				got := shouldRecordMetrics(req)

				if got != tt.want {

					t.Fatalf(
						"expected %v, got %v",
						tt.want,
						got,
					)
				}
			},
		)
	}
}

func TestMetricsEndpoint(t *testing.T) {

	tests := []struct {
		path string
		want string
	}{
		{"/news/daily", "/news/daily"},
		{"/news/general", "/news/general"},
		{"/news/greece", "/news/greece"},
		{"/news/tech", "/news/tech"},
		{"/news/sports", "/news/sports"},
		{"/news/finance", "/news/finance"},
		{"/news/all", "/news/all"},

		{"/news/unknown", "other"},
		{"/random-1234", "other"},
		{"/random-5678", "other"},
		{"/news/tech/extra", "other"},
		{"", "other"},
	}

	for _, tt := range tests {

		got := metricsEndpoint(tt.path)

		if got != tt.want {

			t.Errorf(
				"%s: expected %q, got %q",
				tt.path,
				tt.want,
				got,
			)
		}
	}
}

func TestMetricsMiddlewareRecordsRequest(t *testing.T) {

	beforeTotal := metrics.Total()
	beforeActive := metrics.Active()

	beforeEndpoint := metrics.Endpoints()["/news/tech"]

	called := false

	next := http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		called = true

		if metrics.Active() != beforeActive+1 {
			t.Error("active connection was not incremented")
		}

		w.WriteHeader(http.StatusOK)
	})

	handler := metricsMiddleware(
		model.Runtime{
			HashSalt: "test-salt",
		},
		next,
	)

	req := httptest.NewRequest(
		http.MethodGet,
		"/news/tech",
		nil,
	)

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if !called {
		t.Fatal("middleware did not call downstream handler")
	}

	if metrics.Active() != beforeActive {
		t.Fatal("active connection was not decremented")
	}

	if metrics.Total() != beforeTotal+1 {
		t.Fatal("request total was not incremented")
	}

	if metrics.Endpoints()["/news/tech"] != beforeEndpoint+1 {
		t.Fatal("endpoint count was not incremented")
	}
}

func TestMetricsMiddlewareExcludesAnalytics(t *testing.T) {

	beforeTotal := metrics.Total()
	beforeActive := metrics.Active()

	called := false

	next := http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		called = true

		if metrics.Active() != beforeActive {
			t.Error("analytics inflated active connections")
		}

		w.WriteHeader(http.StatusNoContent)
	})

	handler := metricsMiddleware(
		model.Runtime{
			HashSalt: "test-salt",
		},
		next,
	)

	req := httptest.NewRequest(
		http.MethodPost,
		"/analytics/event",
		nil,
	)

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if !called {
		t.Fatal("analytics request did not reach handler")
	}

	if metrics.Total() != beforeTotal {
		t.Fatal("analytics inflated technical request totals")
	}

	if metrics.Active() != beforeActive {
		t.Fatal("active connection count changed")
	}
}
