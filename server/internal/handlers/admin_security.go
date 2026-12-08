package handlers

import (
	"crypto/sha256"
	"crypto/subtle"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"SeeAll/internal/model"
)

const (
	maxLoginAttempts = 10
	loginWindow      = time.Minute
)

type loginLimiter struct {
	mu sync.Mutex

	started  time.Time
	attempts int
}

func (l *loginLimiter) allow(now time.Time) bool {

	l.mu.Lock()
	defer l.mu.Unlock()

	if l.started.IsZero() ||
		now.Sub(l.started) >= loginWindow {

		l.started = now
		l.attempts = 0
	}

	if l.attempts >= maxLoginAttempts {
		return false
	}

	l.attempts++

	return true
}

func validAdminCredentials(
	runtime model.Runtime,
	user string,
	pass string,
) bool {

	expectedUser := sha256.Sum256(
		[]byte(runtime.User),
	)

	expectedPass := sha256.Sum256(
		[]byte(runtime.Pass),
	)

	providedUser := sha256.Sum256(
		[]byte(user),
	)

	providedPass := sha256.Sum256(
		[]byte(pass),
	)

	userMatch := subtle.ConstantTimeCompare(
		expectedUser[:],
		providedUser[:],
	)

	passMatch := subtle.ConstantTimeCompare(
		expectedPass[:],
		providedPass[:],
	)

	return runtime.User != "" &&
		runtime.Pass != "" &&
		userMatch&passMatch == 1
}

func adminOrigin(runtime model.Runtime) string {

	base := runtime.APIProd

	if runtime.Dev {
		base = runtime.APIDev
	}

	u, err := url.Parse(base)

	if err != nil ||
		u.Host == "" ||
		u.User != nil {

		return ""
	}

	if u.Scheme != "https" &&
		u.Scheme != "http" {

		return ""
	}

	host := strings.ToLower(u.Host)

	if u.Scheme == "https" &&
		u.Port() == "443" {

		host = strings.TrimSuffix(host, ":443")
	}

	if u.Scheme == "http" &&
		u.Port() == "80" {

		host = strings.TrimSuffix(host, ":80")
	}

	return u.Scheme + "://" + host
}

func adminOriginAllowed(
	runtime model.Runtime,
	r *http.Request,
) bool {

	origins := r.Header.Values("Origin")

	if len(origins) != 1 {
		return false
	}

	expected := adminOrigin(runtime)

	return expected != "" &&
		origins[0] == expected
}

func adminSecurityHeaders(w http.ResponseWriter) {

	w.Header().Set(
		"Cache-Control",
		"no-store",
	)

	w.Header().Set(
		"X-Content-Type-Options",
		"nosniff",
	)

	w.Header().Set(
		"X-Frame-Options",
		"DENY",
	)

	w.Header().Set(
		"Referrer-Policy",
		"no-referrer",
	)
}

func loginCookiesIssued(w http.ResponseWriter) bool {

	response := http.Response{
		Header: w.Header(),
	}

	required := map[string]bool{
		"auth_token":    false,
		"refresh_token": false,
		"csrf_token":    false,
	}

	for _, cookie := range response.Cookies() {

		if _, ok := required[cookie.Name]; !ok {
			continue
		}

		if cookie.Value != "" && cookie.MaxAge >= 0 {

			required[cookie.Name] = true
		}
	}

	for _, issued := range required {

		if !issued {
			return false
		}
	}

	return true
}
