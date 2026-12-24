package handlers

import (
	"net/http"
	"slices"
	"strings"
)

func methodAllowed(
	w http.ResponseWriter,
	r *http.Request,
	methods []string,
) bool {

	if slices.Contains(methods, r.Method) {
		return true
	}

	w.Header().Set(
		"Allow",
		strings.Join(methods, ", "),
	)

	return false
}

func requireMethod(
	w http.ResponseWriter,
	r *http.Request,
	methods ...string,
) bool {

	if methodAllowed(w, r, methods) {
		return true
	}

	http.Error(
		w,
		"method not allowed",
		http.StatusMethodNotAllowed,
	)

	return false
}

func requireJSONMethod(
	w http.ResponseWriter,
	r *http.Request,
	methods ...string,
) bool {

	if methodAllowed(w, r, methods) {
		return true
	}

	writeJSONError(
		w,
		http.StatusMethodNotAllowed,
		"method_not_allowed",
	)

	return false
}
