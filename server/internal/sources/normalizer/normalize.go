package normalizer

import (
	"strconv"

	"SeeAll/internal/model"
)

func NormalizeHN(id int, title, url string, ts int64, score *int) model.Post {

	if url == "" {
		url = "https://news.ycombinator.com/item?id=" + strconv.Itoa(id)
	}

	return model.Post{
		ID:     strconv.Itoa(id),
		Title:  title,
		URL:    url,
		Source: "HackerNews",
		Time:   ts,
		Score:  score,
	}
}

func NormalizeNews(id, title, url, source string, ts int64) model.Post {

	return model.Post{
		ID:     id,
		Title:  title,
		URL:    url,
		Source: source,
		Time:   ts,
		Score:  nil,
	}
}
