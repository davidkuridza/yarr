package parser

import "time"

type Feed struct {
	Title   string `json:"title"`
	SiteURL string `json:"site_url"`
	Items   []Item `json:"items"`
}

type Item struct {
	GUID  string    `json:"guid"`
	Date  time.Time `json:"date"`
	URL   string    `json:"url"`
	Title string    `json:"title"`

	Content    string      `json:"content"`
	MediaLinks []MediaLink `json:"media_links"`
}

type MediaLink struct {
	URL         string `json:"url"`
	Type        string `json:"type"`
	Description string `json:"description"`
}
