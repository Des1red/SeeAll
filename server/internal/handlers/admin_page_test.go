package handlers

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"
)

func TestAdminPage(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/admin",
		nil,
	)

	recorder := httptest.NewRecorder()

	AdminPage(recorder, req)

	if recorder.Code != http.StatusOK {

		t.Fatalf(
			"expected 200, got %d: %s",
			recorder.Code,
			recorder.Body.String(),
		)
	}

	body := recorder.Body.String()

	required := []string{
		"SeeAll Analytics",
		`id="filters"`,
		`id="summary"`,
		`id="traffic-chart"`,
		`id="visitor-chart"`,
		`id="categories"`,
		`id="hourly-chart"`,
		`id="heatmap"`,
		`id="publishers"`,
		`id="articles"`,
		`id="server-metrics"`,
		`id="endpoints"`,
		"function initDashboard()",
		"/admin/api/stats?",
		"--purple:",
	}

	for _, expected := range required {

		if !strings.Contains(body, expected) {

			t.Errorf(
				"dashboard missing %q",
				expected,
			)
		}
	}

	if strings.Contains(body, "{{.Nonce}}") {
		t.Fatal("template nonce was not rendered")
	}

	if strings.Contains(body, "{{.CSS}}") {
		t.Fatal("stylesheet was not embedded")
	}

	if strings.Contains(body, "{{.JS}}") {
		t.Fatal("JavaScript was not embedded")
	}

	if strings.Contains(body, "fonts.googleapis.com") {
		t.Fatal("unexpected external font dependency")
	}

	if strings.Contains(body, "onclick=") {
		t.Fatal("inline event handlers are not allowed")
	}
}

func TestAdminPageSecurityHeaders(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/admin",
		nil,
	)

	recorder := httptest.NewRecorder()

	AdminPage(recorder, req)

	headers := recorder.Header()

	expected := map[string]string{
		"Content-Type":           "text/html; charset=utf-8",
		"Cache-Control":          "no-store",
		"X-Content-Type-Options": "nosniff",
		"X-Frame-Options":        "DENY",
		"Referrer-Policy":        "no-referrer",
	}

	for key, value := range expected {

		if headers.Get(key) != value {

			t.Errorf(
				"%s: expected %q, got %q",
				key,
				value,
				headers.Get(key),
			)
		}
	}

	csp := headers.Get(
		"Content-Security-Policy",
	)

	required := []string{
		"default-src 'none'",
		"connect-src 'self'",
		"frame-ancestors 'none'",
		"base-uri 'none'",
		"form-action 'self'",
	}

	for _, directive := range required {

		if !strings.Contains(csp, directive) {

			t.Errorf(
				"missing CSP directive: %s",
				directive,
			)
		}
	}

	if strings.Contains(csp, "'unsafe-inline'") {
		t.Fatal("CSP permits unsafe inline execution")
	}

	if strings.Contains(csp, "'unsafe-eval'") {
		t.Fatal("CSP permits unsafe eval")
	}
}

func getDashboardNonce(t *testing.T) string {

	t.Helper()

	req := httptest.NewRequest(
		http.MethodGet,
		"/admin",
		nil,
	)

	recorder := httptest.NewRecorder()

	AdminPage(recorder, req)

	csp := recorder.Header().Get(
		"Content-Security-Policy",
	)

	pattern := regexp.MustCompile(
		`script-src 'nonce-([a-f0-9]{32})'`,
	)

	match := pattern.FindStringSubmatch(csp)

	if len(match) != 2 {
		t.Fatal("missing or invalid CSP nonce")
	}

	nonce := match[1]

	body := recorder.Body.String()

	if !strings.Contains(
		body,
		`<script nonce="`+nonce+`">`,
	) {
		t.Fatal("script nonce does not match CSP")
	}

	if !strings.Contains(
		body,
		`<style nonce="`+nonce+`">`,
	) {
		t.Fatal("style nonce does not match CSP")
	}

	if !strings.Contains(
		csp,
		"style-src 'nonce-"+nonce+"'",
	) {
		t.Fatal("stylesheet CSP nonce mismatch")
	}

	return nonce
}

func TestAdminPageUniqueNonce(t *testing.T) {

	first := getDashboardNonce(t)
	second := getDashboardNonce(t)

	if first == second {
		t.Fatal("dashboard reused its CSP nonce")
	}
}

func TestAdminPageUnsupportedMethod(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin",
		nil,
	)

	recorder := httptest.NewRecorder()

	AdminPage(recorder, req)

	if recorder.Code != http.StatusMethodNotAllowed {

		t.Fatalf(
			"expected 405, got %d",
			recorder.Code,
		)
	}

	if recorder.Header().Get("Allow") != http.MethodGet {
		t.Fatal("missing allowed HTTP method")
	}
}
