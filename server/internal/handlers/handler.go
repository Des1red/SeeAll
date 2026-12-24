package handlers

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"SeeAll/internal/devmode"
	"SeeAll/internal/sources"
)

func News(w http.ResponseWriter, r *http.Request) {

	if !requireMethod(w, r, http.MethodGet) {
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

	writeJSON(w, http.StatusOK, posts)
	devmode.ShowFuncMetrics(t, posts, time.Since(start))
}
