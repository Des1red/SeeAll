package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log"
	"mime"
	"net/http"
	"time"

	"SeeAll/internal/analytics"
	"SeeAll/internal/database"
	"SeeAll/internal/model"
)

const maxAnalyticsBody = 16 * 1024

func AnalyticsEvent(runtime model.Runtime) http.HandlerFunc {

	return analyticsEventHandler(
		runtime,
		analytics.NewLimiter(),
		time.Now,
	)
}

func analyticsEventHandler(
	runtime model.Runtime,
	limiter *analytics.Limiter,
	now func() time.Time,
) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {

		w.Header().Set("Cache-Control", "no-store")

		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)

			analyticsError(
				w,
				http.StatusMethodNotAllowed,
				"method_not_allowed",
			)
			return
		}

		if !analyticsOriginAllowed(runtime, r) {
			analyticsError(
				w,
				http.StatusForbidden,
				"origin_not_allowed",
			)
			return
		}

		contentType, _, err := mime.ParseMediaType(
			r.Header.Get("Content-Type"),
		)

		if err != nil || contentType != "application/json" {
			analyticsError(
				w,
				http.StatusUnsupportedMediaType,
				"invalid_content_type",
			)
			return
		}

		if !limiter.AllowRequest(now()) {

			analyticsRateLimited(w)

			return
		}

		if !limiter.Acquire() {

			analyticsRateLimited(w)

			return
		}

		defer limiter.Release()

		r.Body = http.MaxBytesReader(
			w,
			r.Body,
			maxAnalyticsBody,
		)

		decoder := json.NewDecoder(r.Body)
		decoder.DisallowUnknownFields()

		var event model.AnalyticsEventInput

		if err := decoder.Decode(&event); err != nil {
			handleAnalyticsDecodeError(w, err)
			return
		}

		// Reject multiple JSON objects in a single request.
		var extra any

		if err := decoder.Decode(&extra); err != io.EOF {
			handleAnalyticsDecodeError(w, err)
			return
		}

		if err := analytics.ValidateEvent(&event); err != nil {

			analyticsError(
				w,
				http.StatusBadRequest,
				"invalid_event",
			)

			return
		}

		if !limiter.AllowVisitor(
			event.VisitorID,
			now(),
		) {

			analyticsRateLimited(w)

			return
		}

		ctx, cancel := context.WithTimeout(
			r.Context(),
			5*time.Second,
		)

		defer cancel()

		err = analytics.RecordEvent(
			ctx,
			database.DB,
			event,
		)
		switch {

		case err == nil:
			w.WriteHeader(http.StatusNoContent)

		case errors.Is(err, analytics.ErrInvalidEvent):
			analyticsError(
				w,
				http.StatusBadRequest,
				"invalid_event",
			)

		case errors.Is(err, analytics.ErrSessionExpired):
			analyticsError(
				w,
				http.StatusConflict,
				"session_expired",
			)

		case errors.Is(err, analytics.ErrSessionConflict):
			analyticsError(
				w,
				http.StatusConflict,
				"session_conflict",
			)

		case errors.Is(err, analytics.ErrEventConflict):
			analyticsError(
				w,
				http.StatusConflict,
				"event_conflict",
			)

		case errors.Is(err, context.DeadlineExceeded):

			w.Header().Set("Retry-After", "2")

			analyticsError(
				w,
				http.StatusServiceUnavailable,
				"analytics_timeout",
			)

		default:
			log.Printf("analytics record failed: %v", err)

			analyticsError(
				w,
				http.StatusInternalServerError,
				"analytics_failed",
			)
		}
	}
}

func analyticsOriginAllowed(
	runtime model.Runtime,
	r *http.Request,
) bool {

	origin := r.Header.Get("Origin")

	if origin == "" {
		return false
	}

	if origin == runtime.ProdOrigin {
		return true
	}

	return runtime.Dev && origin == runtime.DevOrigin
}

func handleAnalyticsDecodeError(
	w http.ResponseWriter,
	err error,
) {

	var sizeErr *http.MaxBytesError

	if errors.As(err, &sizeErr) {
		analyticsError(
			w,
			http.StatusRequestEntityTooLarge,
			"payload_too_large",
		)
		return
	}

	analyticsError(
		w,
		http.StatusBadRequest,
		"invalid_json",
	)
}

func analyticsError(
	w http.ResponseWriter,
	status int,
	code string,
) {

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	json.NewEncoder(w).Encode(map[string]string{
		"error": code,
	})
}

func analyticsRateLimited(w http.ResponseWriter) {

	w.Header().Set("Retry-After", "2")

	analyticsError(
		w,
		http.StatusTooManyRequests,
		"rate_limited",
	)
}
