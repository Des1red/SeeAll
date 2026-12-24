package handlers

import (
	"encoding/json"
	"log"
	"net/http"
)

func writeJSON(
	w http.ResponseWriter,
	status int,
	value any,
) {

	body, err := json.Marshal(value)

	if err != nil {

		log.Printf(
			"JSON encoding failed: %v",
			err,
		)

		status = http.StatusInternalServerError

		body = []byte(
			`{"error":"internal_server_error"}`,
		)
	}

	w.Header().Set(
		"Content-Type",
		"application/json",
	)

	w.WriteHeader(status)

	if _, err := w.Write(append(body, '\n')); err != nil {

		log.Printf(
			"JSON response write failed: %v",
			err,
		)
	}
}

func writeJSONError(
	w http.ResponseWriter,
	status int,
	code string,
) {

	writeJSON(
		w,
		status,
		map[string]string{
			"error": code,
		},
	)
}
