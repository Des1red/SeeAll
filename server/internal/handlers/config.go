package handlers

import (
	"SeeAll/internal/model"
	"net/http"
	"strings"
)

type Config struct {
	API       string `json:"api"`
	Analytics string `json:"analytics"`
}

func ConfigHandler(runtime model.Runtime) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		if !requireMethod(w, r, http.MethodGet) {
			return
		}

		base := runtime.APIProd

		if runtime.Dev {
			base = runtime.APIDev
		}

		base = strings.TrimRight(base, "/")

		cfg := Config{
			API:       base + "/news",
			Analytics: base + "/analytics/event",
		}

		writeJSON(w, http.StatusOK, cfg)
	}
}
