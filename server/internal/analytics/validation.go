package analytics

import (
	"errors"
	"net/url"
	"regexp"
	"strings"

	"SeeAll/internal/model"
)

var (
	ErrInvalidEvent    = errors.New("invalid analytics event")
	ErrEventConflict   = errors.New("event identifier conflict")
	ErrSessionConflict = errors.New("session ownership conflict")
	ErrSessionExpired  = errors.New("session expired or missing")
)

var uuidPattern = regexp.MustCompile(
	`^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`,
)

func validID(id string) bool {
	return uuidPattern.MatchString(id)
}

func ValidateEvent(event *model.AnalyticsEventInput) error {
	if event == nil {
		return ErrInvalidEvent
	}

	if !validID(event.ID) ||
		!validID(event.VisitorID) ||
		!validID(event.SessionID) {
		return ErrInvalidEvent
	}

	if !event.EventType.Valid() {
		return ErrInvalidEvent
	}

	event.Category = strings.TrimSpace(event.Category)
	event.ArticleID = strings.TrimSpace(event.ArticleID)
	event.ArticleTitle = strings.TrimSpace(event.ArticleTitle)
	event.ArticleURL = strings.TrimSpace(event.ArticleURL)
	event.Source = strings.TrimSpace(event.Source)

	switch event.EventType {

	case model.AnalyticsPageView:
		if !model.ValidAnalyticsCategory(event.Category) {
			return ErrInvalidEvent
		}

		if hasArticleData(event) {
			return ErrInvalidEvent
		}

	case model.AnalyticsLinkClick:
		if !model.ValidAnalyticsCategory(event.Category) {
			return ErrInvalidEvent
		}

		if event.ArticleID == "" ||
			len(event.ArticleID) > 1024 ||
			event.ArticleTitle == "" ||
			len(event.ArticleTitle) > 1024 ||
			event.Source == "" ||
			len(event.Source) > 256 {
			return ErrInvalidEvent
		}

		cleanURL, err := sanitizeArticleURL(event.ArticleURL)
		if err != nil {
			return err
		}

		event.ArticleURL = cleanURL

	case model.AnalyticsSessionStart,
		model.AnalyticsHeartbeat:

		if event.Category != "" || hasArticleData(event) {
			return ErrInvalidEvent
		}
	}

	return nil
}

func hasArticleData(event *model.AnalyticsEventInput) bool {
	return event.ArticleID != "" ||
		event.ArticleTitle != "" ||
		event.ArticleURL != "" ||
		event.Source != ""
}

func sanitizeArticleURL(raw string) (string, error) {
	if raw == "" || len(raw) > 4096 {
		return "", ErrInvalidEvent
	}

	u, err := url.Parse(raw)
	if err != nil {
		return "", ErrInvalidEvent
	}

	if u.Scheme != "https" && u.Scheme != "http" {
		return "", ErrInvalidEvent
	}

	if u.Hostname() == "" || u.User != nil {
		return "", ErrInvalidEvent
	}

	u.Fragment = ""
	u.RawFragment = ""

	// Avoid collecting tracking parameters or
	// potentially sensitive query parameters.
	query := u.Query()

	u.RawQuery = ""
	u.ForceQuery = false

	// HackerNews uses numeric query parameters
	// to identify discussion pages.
	if strings.EqualFold(u.Hostname(), "news.ycombinator.com") &&
		u.Path == "/item" {

		id := query.Get("id")

		if isNumeric(id) && len(id) <= 20 {
			values := url.Values{}
			values.Set("id", id)
			u.RawQuery = values.Encode()
		}
	}

	return u.String(), nil
}

func isNumeric(value string) bool {
	if value == "" {
		return false
	}

	for _, c := range value {
		if c < '0' || c > '9' {
			return false
		}
	}

	return true
}
