package handlers

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWriteJSON(t *testing.T) {

	tests := []struct {
		value  any
		status int
		body   string
	}{
		{
			[]string{},
			http.StatusOK,
			"[]\n",
		},
		{
			make(chan int),
			http.StatusInternalServerError,
			`{"error":"internal_server_error"}` + "\n",
		},
	}

	for _, tt := range tests {

		w := httptest.NewRecorder()

		w.Header().Set(
			"Cache-Control",
			"no-store",
		)

		writeJSON(
			w,
			http.StatusOK,
			tt.value,
		)

		h := w.Result().Header

		if w.Code != tt.status ||
			w.Body.String() != tt.body ||
			h.Get("Content-Type") != "application/json" ||
			h.Get("Cache-Control") != "no-store" {

			t.Fatalf(
				"got %d %v %q",
				w.Code,
				h,
				w.Body.String(),
			)
		}
	}
}
