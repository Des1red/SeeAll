package http

import (
	"encoding/json"
	"net/http"
	"time"
)

var jsonClient = &http.Client{
	Timeout: 8 * time.Second,
}

func FetchJSON(url string, target any) error {

	resp, err := jsonClient.Get(url)

	if err != nil {
		return err
	}

	defer resp.Body.Close()

	if err := CheckStatus(resp); err != nil {
		return err
	}

	return json.NewDecoder(resp.Body).Decode(target)
}
