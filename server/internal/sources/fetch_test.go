package sources

import (
	"testing"

	"SeeAll/internal/model"
)

func TestFetchAllNews(t *testing.T) {

	original := sources
	sources = nil

	t.Cleanup(func() {
		sources = original
	})

	categories := []string{
		model.AudienceDaily,
		model.AudienceGreece,
		model.AudienceTech,
		model.AudienceSports,
		model.AudienceFinance,
		model.AudienceGeneral,
		"discover",
	}

	calls := make([]int, len(categories))

	for i, category := range categories {

		RegisterSource(Source{
			Name:   category,
			Type:   category,
			Policy: PolicyStandard,

			Fetch: func() ([]model.Post, error) {

				calls[i]++

				return []model.Post{
					{
						ID:     category,
						Source: category,
						URL:    "https://example.com/" + category,
						Time:   int64(i + 1),
					},
				}, nil
			},
		})
	}

	posts, err := FetchByType(model.AudienceAll)

	if err != nil {
		t.Fatal(err)
	}

	if len(posts) != 5 {
		t.Fatalf("expected 5 posts, got %d", len(posts))
	}

	for i, post := range posts {

		expected := categories[4-i]

		if post.Source != expected {
			t.Fatalf(
				"expected %q, got %q",
				expected,
				post.Source,
			)
		}
	}

	if calls[5] != 0 || calls[6] != 0 {
		t.Fatal("non-news sources were fetched")
	}

	_, err = FetchByType(model.AudienceTech)

	if err != nil {
		t.Fatal(err)
	}

	if calls[2] != 1 {
		t.Fatal("technology cache was not reused")
	}
}
