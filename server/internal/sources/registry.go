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
