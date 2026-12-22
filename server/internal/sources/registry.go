package sources

import "SeeAll/internal/model"

type Source struct {
	Name   string
	Type   string
	Policy FetchPolicy

	Fetch func() ([]model.Post, error)

	BrowserHeaders bool

	cache *sourceCache
}

var sources []Source

func RegisterSource(s Source) {

	if s.Policy <= 0 {
		s.Policy = DefaultPolicy
	}

	s.cache = &sourceCache{}

	sources = append(sources, s)
}

func GetSources() []Source {
	return sources
}

func GetSourceTypes() []string {

	types := make(
		[]string,
		0,
		len(sources),
	)

	seen := make(
		map[string]struct{},
		len(sources),
	)

	for _, source := range sources {

		if source.Type == "" ||
			source.Type == model.AudienceAll {

			continue
		}

		if _, exists := seen[source.Type]; exists {
			continue
		}

		seen[source.Type] = struct{}{}

		types = append(types, source.Type)
	}

	return types
}
