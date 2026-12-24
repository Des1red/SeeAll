package handlers

import (
	"bytes"
	"crypto/rand"
	_ "embed"
	"encoding/hex"
	"html/template"
	"log"
	"net/http"
)

//go:embed admin/dashboard.gohtml
var dashboardHTML string

//go:embed admin/dashboard.css
var dashboardCSS string

//go:embed admin/dashboard.js
var dashboardJS string

var dashboardTemplate = template.Must(
	template.New("dashboard").Parse(dashboardHTML),
)

type dashboardTemplateData struct {
	Nonce string
	CSS   template.CSS
	JS    template.JS
}

func AdminPage(w http.ResponseWriter, r *http.Request) {

	w.Header().Set(
		"Cache-Control",
		"no-store",
	)

	if !requireMethod(w, r, http.MethodGet) {
		return
	}

	if r.Method != http.MethodGet {

		w.Header().Set("Allow", http.MethodGet)

		http.Error(
			w,
			"method not allowed",
			http.StatusMethodNotAllowed,
		)

		return
	}

	random := make([]byte, 16)

	if _, err := rand.Read(random); err != nil {

		log.Printf(
			"admin nonce generation failed: %v",
			err,
		)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	nonce := hex.EncodeToString(random)

	data := dashboardTemplateData{
		Nonce: nonce,

		// These are trusted, compile-time assets.
		CSS: template.CSS(dashboardCSS),
		JS:  template.JS(dashboardJS),
	}

	var body bytes.Buffer

	if err := dashboardTemplate.Execute(
		&body,
		data,
	); err != nil {

		log.Printf(
			"admin template rendering failed: %v",
			err,
		)

		http.Error(
			w,
			"internal server error",
			http.StatusInternalServerError,
		)

		return
	}

	w.Header().Set(
		"Content-Type",
		"text/html; charset=utf-8",
	)

	w.Header().Set(
		"Content-Security-Policy",

		"default-src 'none'; "+
			"script-src 'nonce-"+nonce+"'; "+
			"style-src 'nonce-"+nonce+"'; "+
			"connect-src 'self'; "+
			"frame-ancestors 'none'; "+
			"base-uri 'none'; "+
			"form-action 'self'",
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

	w.WriteHeader(http.StatusOK)

	if _, err := w.Write(body.Bytes()); err != nil {
		log.Printf(
			"admin response write failed: %v",
			err,
		)
	}
}
