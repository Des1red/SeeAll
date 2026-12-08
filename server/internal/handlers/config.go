package handlers

import (
	"SeeAll/internal/model"
	"encoding/json"
	"net/http"
	"strings"
)

type Config struct {
	API       string `json:"api"`
	Analytics string `json:"analytics"`
}

func ConfigHandler(runtime model.Runtime) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		if r.Method != http.MethodGet {
			http.Error(
				w,
				"method not allowed",
				http.StatusMethodNotAllowed,
			)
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

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(cfg)
	}
}
