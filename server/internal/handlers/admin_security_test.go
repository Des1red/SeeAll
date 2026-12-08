package handlers

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"SeeAll/internal/database/store"
	"SeeAll/internal/model"

	"github.com/Des1red/goauthlib/goauth"
)

func adminTestRuntime() model.Runtime {

	return model.Runtime{
		APIProd: "https://admin.example.com",
		User:    "administrator",
		Pass:    "test-password",
	}
}

func TestAdminOriginAllowed(t *testing.T) {

	runtime := adminTestRuntime()

	tests := []struct {
		origin string
		want   bool
	}{
		{"https://admin.example.com", true},
		{"http://admin.example.com", false},
		{"https://evil.example.com", false},
		{"https://admin.example.com.evil.com", false},
		{"https://admin.example.com:8443", false},
		{"https://admin.example.com/path", false},
		{"null", false},
		{"", false},
	}

	for _, tt := range tests {

		req := httptest.NewRequest(
			http.MethodPost,
			"/admin/login",
			nil,
		)

		if tt.origin != "" {
			req.Header.Set("Origin", tt.origin)
		}

		if got := adminOriginAllowed(runtime, req); got != tt.want {

			t.Errorf(
				"origin %q: expected %v, got %v",
				tt.origin,
				tt.want,
				got,
			)
		}
	}
}

func TestAdminDevelopmentOrigin(t *testing.T) {

	runtime := adminTestRuntime()

	runtime.Dev = true
	runtime.APIDev = "http://localhost:8080"

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/login",
		nil,
	)

	req.Header.Set(
		"Origin",
		"http://localhost:8080",
	)

	if !adminOriginAllowed(runtime, req) {
		t.Fatal("local admin origin rejected")
	}

	req.Header.Set(
		"Origin",
		"https://admin.example.com",
	)

	if adminOriginAllowed(runtime, req) {
		t.Fatal("production origin accepted in development")
	}
}

func TestAdminOriginDefaultPort(t *testing.T) {

	runtime := adminTestRuntime()

	runtime.APIProd =
		"https://admin.example.com:443"

	if adminOrigin(runtime) !=
		"https://admin.example.com" {

		t.Fatal("default HTTPS port was not normalized")
	}
}

func TestAdminDuplicateOriginRejected(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/login",
		nil,
	)

	req.Header.Add(
		"Origin",
		"https://admin.example.com",
	)

	req.Header.Add(
		"Origin",
		"https://evil.example.com",
	)

	if adminOriginAllowed(adminTestRuntime(), req) {
		t.Fatal("multiple Origin headers accepted")
	}
}

func TestAdminCredentials(t *testing.T) {

	runtime := adminTestRuntime()

	tests := []struct {
		user string
		pass string
		want bool
	}{
		{"administrator", "test-password", true},
		{"administrator", "wrong", false},
		{"wrong", "test-password", false},
		{"wrong", "wrong", false},
		{"", "", false},
	}

	for _, tt := range tests {

		got := validAdminCredentials(
			runtime,
			tt.user,
			tt.pass,
		)

		if got != tt.want {
			t.Fatal("incorrect credential validation")
		}
	}

	if validAdminCredentials(model.Runtime{}, "", "") {
		t.Fatal("empty runtime credentials accepted")
	}
}

func TestLoginLimiter(t *testing.T) {

	limiter := &loginLimiter{}

	now := time.Unix(1700000000, 0)

	for i := 0; i < maxLoginAttempts; i++ {

		if !limiter.allow(now) {
			t.Fatal("login throttled prematurely")
		}
	}

	if limiter.allow(now) {
		t.Fatal("login attempt limit exceeded")
	}

	if limiter.allow(now.Add(59 * time.Second)) {
		t.Fatal("login window reset prematurely")
	}

	if !limiter.allow(now.Add(time.Minute)) {
		t.Fatal("login window failed to reset")
	}
}

func newAdminLoginRequest(
	user string,
	pass string,
	origin string,
) *http.Request {

	form := url.Values{
		"user": {user},
		"pass": {pass},
	}

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/login",
		strings.NewReader(form.Encode()),
	)

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	if origin != "" {
		req.Header.Set("Origin", origin)
	}

	return req
}

func TestAdminLoginRejectsCrossOrigin(t *testing.T) {

	runtime := adminTestRuntime()

	req := newAdminLoginRequest(
		runtime.User,
		runtime.Pass,
		"https://evil.example.com",
	)

	recorder := httptest.NewRecorder()

	AdminLogin(runtime).ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", recorder.Code)
	}
}

func TestAdminLoginRateLimited(t *testing.T) {

	runtime := adminTestRuntime()

	handler := AdminLogin(runtime)

	for i := 0; i < maxLoginAttempts; i++ {

		req := newAdminLoginRequest(
			runtime.User,
			"incorrect-password",
			adminOrigin(runtime),
		)

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, req)

		if recorder.Code != http.StatusUnauthorized {
			t.Fatalf("expected 401, got %d", recorder.Code)
		}
	}

	req := newAdminLoginRequest(
		runtime.User,
		"incorrect-password",
		adminOrigin(runtime),
	)

	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, req)

	if recorder.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429, got %d", recorder.Code)
	}

	if recorder.Header().Get("Retry-After") == "" {
		t.Fatal("missing Retry-After header")
	}
}

func TestAdminLoginRejectsQueryCredentials(t *testing.T) {

	runtime := adminTestRuntime()

	req := httptest.NewRequest(
		http.MethodPost,
		"/admin/login?user=administrator&pass=test-password",
		strings.NewReader(""),
	)

	req.Header.Set(
		"Content-Type",
		"application/x-www-form-urlencoded",
	)

	req.Header.Set(
		"Origin",
		adminOrigin(runtime),
	)

	recorder := httptest.NewRecorder()

	AdminLogin(runtime).ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusUnauthorized {
		t.Fatal("URL query credentials were accepted")
	}
}

func TestAdminLoginPageSecurity(t *testing.T) {

	req := httptest.NewRequest(
		http.MethodGet,
		"/admin/login",
		nil,
	)

	recorder := httptest.NewRecorder()

	AdminLogin(adminTestRuntime()).ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", recorder.Code)
	}

	if recorder.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("login page can be cached")
	}

	if recorder.Header().Get("Referrer-Policy") != "strict-origin" {
		t.Fatal("incorrect login referrer policy")
	}

	if recorder.Header().Get("Content-Security-Policy") == "" {
		t.Fatal("login page is missing CSP")
	}

	if strings.Contains(
		recorder.Body.String(),
		"fonts.googleapis.com",
	) {
		t.Fatal("external font dependency remains")
	}
}

func TestAdminLogoutRestrictions(t *testing.T) {

	runtime := adminTestRuntime()

	handler := AdminLogout(runtime)

	tests := []struct {
		method string
		origin string
		want   int
	}{
		{
			http.MethodGet,
			adminOrigin(runtime),
			http.StatusMethodNotAllowed,
		},
		{
			http.MethodPost,
			"https://evil.example.com",
			http.StatusForbidden,
		},
		{
			http.MethodPost,
			"",
			http.StatusForbidden,
		},
	}

	for _, tt := range tests {

		req := httptest.NewRequest(
			tt.method,
			"/admin/logout",
			nil,
		)

		if tt.origin != "" {
			req.Header.Set("Origin", tt.origin)
		}

		recorder := httptest.NewRecorder()

		handler.ServeHTTP(recorder, req)

		if recorder.Code != tt.want {

			t.Fatalf(
				"expected %d, got %d",
				tt.want,
				recorder.Code,
			)
		}
	}
}

func TestAdminAuthenticationFlow(t *testing.T) {

	db := setupAnalyticsDB(t)

	schema, err := os.ReadFile(
		"../database/schema/001_tokens.sql",
	)

	if err != nil {
		t.Fatal(err)
	}

	if _, err := db.Exec(string(schema)); err != nil {
		t.Fatal(err)
	}

	goauth.JWTSecret(
		[]byte(strings.Repeat("x", 32)),
	)

	goauth.UseStore(
		store.NewAuthTokenStore(),
	)

	goauth.Cookies(goauth.CookieConfig{
		Secure:   true,
		SameSite: http.SameSiteStrictMode,
		Path:     "/",
	})

	runtime := adminTestRuntime()

	login := newAdminLoginRequest(
		runtime.User,
		runtime.Pass,
		adminOrigin(runtime),
	)

	loginResponse := httptest.NewRecorder()

	AdminLogin(runtime).ServeHTTP(
		loginResponse,
		login,
	)

	if loginResponse.Code != http.StatusSeeOther {

		t.Fatalf(
			"login failed: %d %s",
			loginResponse.Code,
			loginResponse.Body.String(),
		)
	}

	cookies := loginResponse.Result().Cookies()

	attachCookies := func(req *http.Request) {

		for _, cookie := range cookies {

			if cookie.Value != "" && cookie.MaxAge >= 0 {
				req.AddCookie(cookie)
			}
		}
	}

	protected := goauth.Admin(func(
		w http.ResponseWriter,
		r *http.Request,
	) {

		w.WriteHeader(http.StatusNoContent)
	})

	// Unauthenticated requests must not reach
	// the protected admin handler.
	anonymous := httptest.NewRequest(
		http.MethodGet,
		"/admin",
		nil,
	)

	anonymousResponse := httptest.NewRecorder()

	protected.ServeHTTP(
		anonymousResponse,
		anonymous,
	)

	if anonymousResponse.Code == http.StatusNoContent {
		t.Fatal("anonymous request accessed admin route")
	}

	// The newly issued admin session must work.
	authenticated := httptest.NewRequest(
		http.MethodGet,
		"/admin",
		nil,
	)

	attachCookies(authenticated)

	authResponse := httptest.NewRecorder()

	protected.ServeHTTP(
		authResponse,
		authenticated,
	)

	if authResponse.Code != http.StatusNoContent {
		t.Fatalf(
			"authenticated request rejected: %d",
			authResponse.Code,
		)
	}

	// Revoke the session through logout.
	logout := httptest.NewRequest(
		http.MethodPost,
		"/admin/logout",
		nil,
	)

	logout.Header.Set(
		"Origin",
		adminOrigin(runtime),
	)

	attachCookies(logout)

	logoutResponse := httptest.NewRecorder()

	AdminLogout(runtime).ServeHTTP(
		logoutResponse,
		logout,
	)

	if logoutResponse.Code != http.StatusNoContent {
		t.Fatalf(
			"logout failed: %d",
			logoutResponse.Code,
		)
	}

	// Reusing the old cookies must fail.
	revoked := httptest.NewRequest(
		http.MethodGet,
		"/admin",
		nil,
	)

	attachCookies(revoked)

	revokedResponse := httptest.NewRecorder()

	protected.ServeHTTP(
		revokedResponse,
		revoked,
	)

	if revokedResponse.Code == http.StatusNoContent {
		t.Fatal("revoked session still has admin access")
	}

	var count int

	err = db.QueryRow(`
		SELECT COUNT(*)
		FROM tokens
	`).Scan(&count)

	if err != nil {
		t.Fatal(err)
	}

	if count != 0 {
		t.Fatalf("expected revoked tokens, found %d", count)
	}
}

func TestAdminLoginStoreFailure(t *testing.T) {

	// This creates analytics tables but deliberately
	// does not create the tokens table.
	setupAnalyticsDB(t)

	goauth.JWTSecret(
		[]byte(strings.Repeat("x", 32)),
	)

	goauth.UseStore(
		store.NewAuthTokenStore(),
	)

	runtime := adminTestRuntime()

	req := newAdminLoginRequest(
		runtime.User,
		runtime.Pass,
		adminOrigin(runtime),
	)

	recorder := httptest.NewRecorder()

	AdminLogin(runtime).ServeHTTP(
		recorder,
		req,
	)

	if recorder.Code != http.StatusInternalServerError {

		t.Fatalf(
			"expected failed session creation, got %d",
			recorder.Code,
		)
	}

	if len(recorder.Result().Cookies()) != 0 {
		t.Fatal("failed login issued session cookies")
	}
}
