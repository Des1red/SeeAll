package analytics

import (
	"errors"
	"strings"
	"testing"

	"SeeAll/internal/model"
)

func validPageView() model.AnalyticsEventInput {
	return model.AnalyticsEventInput{
		ID:        "11111111-1111-4111-8111-111111111111",
		VisitorID: "22222222-2222-4222-8222-222222222222",
		SessionID: "33333333-3333-4333-8333-333333333333",
		EventType: model.AnalyticsPageView,
		Category:  model.AudienceTech,
	}
}

func validLinkClick() model.AnalyticsEventInput {
	event := validPageView()

	event.EventType = model.AnalyticsLinkClick
	event.ArticleID = "123456"
	event.ArticleTitle = "Example Article"
	event.ArticleURL = "https://example.com/article"
	event.Source = "Example News"

	return event
}

func TestValidateEvent(t *testing.T) {

	tests := []struct {
		name    string
		event   model.AnalyticsEventInput
		change  func(*model.AnalyticsEventInput)
		wantErr bool
	}{
		{
			name:  "valid page view",
			event: validPageView(),
		},
		{
			name:  "valid link click",
			event: validLinkClick(),
		},
		{
			name:  "valid heartbeat",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.EventType = model.AnalyticsHeartbeat
				e.Category = ""
			},
		},
		{
			name:  "valid session start",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.EventType = model.AnalyticsSessionStart
				e.Category = ""
			},
		},
		{
			name:  "invalid event ID",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.ID = "invalid"
			},
			wantErr: true,
		},
		{
			name:  "invalid visitor ID",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.VisitorID = ""
			},
			wantErr: true,
		},
		{
			name:  "invalid session ID",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.SessionID = "invalid"
			},
			wantErr: true,
		},
		{
			name:  "invalid event type",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.EventType = "unknown"
			},
			wantErr: true,
		},
		{
			name:  "invalid category",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.Category = "unknown"
			},
			wantErr: true,
		},
		{
			name:  "missing category",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.Category = ""
			},
			wantErr: true,
		},
		{
			name:  "article data on page view",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleID = "123"
			},
			wantErr: true,
		},
		{
			name:  "category on heartbeat",
			event: validPageView(),
			change: func(e *model.AnalyticsEventInput) {
				e.EventType = model.AnalyticsHeartbeat
			},
			wantErr: true,
		},
		{
			name:  "article data on session start",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.EventType = model.AnalyticsSessionStart
				e.Category = ""
			},
			wantErr: true,
		},
		{
			name:  "missing article ID",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleID = ""
			},
			wantErr: true,
		},
		{
			name:  "missing article title",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleTitle = ""
			},
			wantErr: true,
		},
		{
			name:  "missing source",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.Source = ""
			},
			wantErr: true,
		},
		{
			name:  "oversized article title",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleTitle = strings.Repeat("a", 1025)
			},
			wantErr: true,
		},
		{
			name:  "oversized source",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.Source = strings.Repeat("a", 257)
			},
			wantErr: true,
		},
		{
			name:  "javascript URL rejected",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleURL = "javascript:alert(1)"
			},
			wantErr: true,
		},
		{
			name:  "relative URL rejected",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleURL = "/article"
			},
			wantErr: true,
		},
		{
			name:  "URL credentials rejected",
			event: validLinkClick(),
			change: func(e *model.AnalyticsEventInput) {
				e.ArticleURL = "https://user:pass@example.com"
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			event := tt.event

			if tt.change != nil {
				tt.change(&event)
			}

			err := ValidateEvent(&event)

			if tt.wantErr {
				if !errors.Is(err, ErrInvalidEvent) {
					t.Fatalf(
						"expected ErrInvalidEvent, got %v",
						err,
					)
				}

				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

func TestValidateNilEvent(t *testing.T) {
	if err := ValidateEvent(nil); !errors.Is(
		err,
		ErrInvalidEvent,
	) {
		t.Fatalf("expected ErrInvalidEvent, got %v", err)
	}
}

func TestSanitizeArticleURL(t *testing.T) {

	tests := []struct {
		name string
		raw  string
		want string
	}{
		{
			name: "remove tracking parameters",
			raw:  "https://example.com/article?utm_source=seeall",
			want: "https://example.com/article",
		},
		{
			name: "remove fragment",
			raw:  "https://example.com/article#comments",
			want: "https://example.com/article",
		},
		{
			name: "remove sensitive query parameters",
			raw:  "https://example.com/article?token=secret",
			want: "https://example.com/article",
		},
		{
			name: "preserve HackerNews article ID",
			raw:  "https://news.ycombinator.com/item?id=123&ref=test",
			want: "https://news.ycombinator.com/item?id=123",
		},
		{
			name: "remove invalid HackerNews ID",
			raw:  "https://news.ycombinator.com/item?id=invalid",
			want: "https://news.ycombinator.com/item",
		},
		{
			name: "remove HackerNews ID on unrelated host",
			raw:  "https://example.com/item?id=123",
			want: "https://example.com/item",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {

			got, err := sanitizeArticleURL(tt.raw)

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if got != tt.want {
				t.Fatalf(
					"expected %q, got %q",
					tt.want,
					got,
				)
			}
		})
	}
}
