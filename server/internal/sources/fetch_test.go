package sources

import (
	"errors"
	"testing"

	"SeeAll/internal/model"
)

func TestFetchAllNews(t *testing.T) {

	original := sources
	sources = nil

	t.Cleanup(func() {
		sources = original
	})

	includedCategories := model.AllNewsCategories()

	categories := append(
		[]string{},
		includedCategories...,
	)

	categories = append(
		categories,
		model.AudienceGeneral,
		"discover",
	)

	calls := make([]int, len(categories))

	for i, category := range categories {

		i := i
		category := category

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
						URL: "https://example.com/" +
							category,
						Time: int64(i + 1),
					},
				}, nil
			},
		})
	}

	posts, err := FetchByType(
		model.AudienceAll,
	)

	if err != nil {
		t.Fatal(err)
	}

	if got, want := len(posts),
		len(includedCategories); got != want {

		t.Fatalf(
			"expected %d posts, got %d",
			want,
			got,
		)
	}

	for i, post := range posts {

		expected := includedCategories[len(includedCategories)-1-i]

		if post.Source != expected {

			t.Fatalf(
				"expected %q, got %q",
				expected,
				post.Source,
			)
		}
	}

	for i := len(includedCategories); i < len(categories); i++ {

		if calls[i] != 0 {
			t.Fatalf(
				"non-news source %q was fetched",
				categories[i],
			)
		}
	}

	techIndex := -1

	for i, category := range categories {

		if category == model.AudienceTech {
			techIndex = i
			break
		}
	}

	if techIndex == -1 {
		t.Fatal("technology category is missing")
	}

	_, err = FetchByType(
		model.AudienceTech,
	)

	if err != nil {
		t.Fatal(err)
	}

	if calls[techIndex] != 1 {
		t.Fatal("technology cache was not reused")
	}
}

func TestFetchByTypeFailures(t *testing.T) {

	original := sources

	defer func() {
		sources = original
	}()

	sources = nil

	RegisterSource(Source{
		Name: "offline",
		Type: "demo",

		Fetch: func() ([]model.Post, error) {
			return nil, errors.New("offline")
		},
	})

	if _, err := FetchByType("demo"); !errors.Is(
		err,
		ErrAllSourcesFailed,
	) {
		t.Fatalf("expected full failure, got %v", err)
	}

	RegisterSource(Source{
		Name: "empty",
		Type: "demo",

		Fetch: func() ([]model.Post, error) {
			return []model.Post{}, nil
		},
	})

	if posts, err := FetchByType("demo"); err != nil ||
		len(posts) != 0 {

		t.Fatalf(
			"valid empty response: %v, %v",
			posts,
			err,
		)
	}

	RegisterSource(Source{
		Name: "online",
		Type: "demo",

		Fetch: func() ([]model.Post, error) {
			return []model.Post{
				{URL: "https://example.org/article"},
			}, nil
		},
	})

	if posts, err := FetchByType("demo"); err != nil ||
		len(posts) != 1 {

		t.Fatalf(
			"partial success: %v, %v",
			posts,
			err,
		)
	}
}
