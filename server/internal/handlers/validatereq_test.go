package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"SeeAll/internal/model"
)

func TestRejectedMethods(t *testing.T) {

	rt := model.Runtime{}

	tests := []struct {
		handler http.HandlerFunc
		allow   string
		json    bool
	}{
		{News, "GET", false},
		{ConfigHandler(rt), "GET", false},
		{AdminPage, "GET", false},
		{AdminLogin(rt), "GET, POST", false},
		{AdminLogout(rt), "POST", false},
		{AdminStats, "GET", true},
		{AnalyticsEvent(rt), "POST", true},
	}

	for i, tt := range tests {

		w := httptest.NewRecorder()

		req := httptest.NewRequest(
			http.MethodPut,
			"/",
			nil,
		)

		tt.handler(w, req)

		h := w.Result().Header

		wantBody := "method not allowed\n"
		wantType := "text/plain; charset=utf-8"

		if tt.json {

			wantBody = `{"error":"method_not_allowed"}` + "\n"
			wantType = "application/json"
		}

		if w.Code != http.StatusMethodNotAllowed ||
			h.Get("Allow") != tt.allow ||
			h.Get("Content-Type") != wantType ||
			w.Body.String() != wantBody {

			t.Errorf(
				"handler %d: %d %v %q",
				i,
				w.Code,
				h,
				w.Body.String(),
			)
		}
	}
}
