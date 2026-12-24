package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"time"

	"SeeAll/internal/devmode"
	"SeeAll/internal/sources"
)

func News(w http.ResponseWriter, r *http.Request) {

	if !validateGET(w, r) {
		return
	}
	start := time.Now()
	// /news/greece → greece
	t := strings.TrimPrefix(r.URL.Path, "/news/")

	if t == "" {
		http.Error(w, "missing news type", http.StatusBadRequest)
		return
	}

	posts, err := sources.FetchByType(t)

	if errors.Is(err, sources.ErrAllSourcesFailed) {

		http.Error(
			w,
			"failed to fetch sources",
			http.StatusBadGateway,
		)

		return
	}

	if err != nil {

		http.Error(
			w,
			"failed to fetch sources",
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(posts)
	devmode.ShowFuncMetrics(t, posts, time.Since(start))
}
