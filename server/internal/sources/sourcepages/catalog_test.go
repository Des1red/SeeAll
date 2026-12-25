package sourcepages

import (
	"testing"

	"SeeAll/internal/sources"
)

func TestCatalogRegistration(t *testing.T) {

	registered := sources.GetSources()

	if len(registered) == 0 {
		t.Fatal("no sources registered")
	}

	seen := make(
		map[string]bool,
		len(registered),
	)

	for _, src := range registered {

		if src.Name == "" ||
			src.URL == "" ||
			src.Fetch == nil {

			t.Errorf(
				"incomplete registration for %q",
				src.Name,
			)
		}

		if seen[src.Name] {

			t.Errorf(
				"source registered twice: %q",
				src.Name,
			)
		}

		seen[src.Name] = true
	}
}
