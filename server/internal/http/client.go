package http

import (
	"net/http"
	"time"
)

var feedClient = &http.Client{
	Timeout: 8 * time.Second,
}

var jsonClient = &http.Client{
	Timeout: 4 * time.Second,
}

var externalClient = newExternalClient()
