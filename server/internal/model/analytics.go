package model

type AnalyticsEventType string

const (
	AnalyticsPageView     AnalyticsEventType = "page_view"
	AnalyticsLinkClick    AnalyticsEventType = "link_click"
	AnalyticsSessionStart AnalyticsEventType = "session_start"
	AnalyticsHeartbeat    AnalyticsEventType = "heartbeat"
)

type AnalyticsVisitor struct {
	ID          string `json:"id"`
	FirstSeenAt int64  `json:"first_seen_at"`
	LastSeenAt  int64  `json:"last_seen_at"`
}

type AnalyticsSession struct {
	ID         string `json:"id"`
	VisitorID  string `json:"visitor_id"`
	StartedAt  int64  `json:"started_at"`
	LastSeenAt int64  `json:"last_seen_at"`
}

type AnalyticsEventInput struct {
	ID        string             `json:"id"`
	VisitorID string             `json:"visitor_id"`
	SessionID string             `json:"session_id"`
	EventType AnalyticsEventType `json:"event_type"`

	Category string `json:"category,omitempty"`

	ArticleID    string `json:"article_id,omitempty"`
	ArticleTitle string `json:"article_title,omitempty"`
	ArticleURL   string `json:"article_url,omitempty"`
	Source       string `json:"source,omitempty"`
}

type AnalyticsEvent struct {
	AnalyticsEventInput

	CreatedAt int64 `json:"created_at"`
}

func (t AnalyticsEventType) Valid() bool {
	switch t {
	case AnalyticsPageView,
		AnalyticsLinkClick,
		AnalyticsSessionStart,
		AnalyticsHeartbeat:
		return true

	default:
		return false
	}
}

func ValidAnalyticsCategory(category string) bool {
	switch category {
	case AudienceAll,
		AudienceDaily,
		AudienceGeneral,
		AudienceGreece,
		AudienceTech,
		AudienceSports,
		AudienceFinance:
		return true

	default:
		return false
	}
}
