package sources

import (
	"slices"
	"testing"

	"SeeAll/internal/model"
)

func TestGetSourceTypes(t *testing.T) {

	original := sources
	sources = nil

	t.Cleanup(func() {
		sources = original
	})

	types := []string{
		model.AudienceDaily,
		model.AudienceGreece,
		model.AudienceGeneral,
		model.AudienceDaily,
		model.AudienceAll,
		"",
	}

	for _, sourceType := range types {

		RegisterSource(Source{
			Name:   sourceType,
			Type:   sourceType,
			Policy: PolicyStandard,
		})
	}

	got := GetSourceTypes()

	want := []string{
		model.AudienceDaily,
		model.AudienceGreece,
		model.AudienceGeneral,
	}

	if !slices.Equal(got, want) {

		t.Fatalf(
			"expected source types %v, got %v",
			want,
			got,
		)
	}
}
