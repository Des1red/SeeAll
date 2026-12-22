package model

type Post struct {
	ID           string `json:"id"`
	Title        string `json:"title"`
	URL          string `json:"url"`
	Image        string `json:"image,omitempty"`
	ImagePageURL string `json:"-"`
	Source       string `json:"source"`
	Time         int64  `json:"time"`
	Score        *int   `json:"score"`
}
