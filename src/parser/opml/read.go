package opml

import (
	"cmp"
	"encoding/xml"
	"fmt"
	"io"
	"strings"

	"golang.org/x/net/html/charset"
)

type opml struct {
	XMLName  xml.Name  `xml:"opml"`
	Outlines []outline `xml:"body>outline"`
}

type outline struct {
	Title    string    `xml:"text,attr"`
	Title2   string    `xml:"title,attr,omitempty"`
	FeedUrl  string    `xml:"xmlUrl,attr,omitempty"`
	SiteUrl  string    `xml:"htmlUrl,attr,omitempty"`
	Outlines []outline `xml:"outline,omitempty"`
}

func buildFolder(title string, outlines []outline) Folder {
	folder := Folder{Title: title}
	for _, outline := range outlines {
		name := cmp.Or(outline.Title, outline.Title2)
		if feedURL := strings.TrimSpace(outline.FeedUrl); feedURL != "" {
			folder.Feeds = append(folder.Feeds, Feed{
				Title:   name,
				FeedUrl: feedURL,
				SiteUrl: outline.SiteUrl,
			})
		} else if subfolder := buildFolder(name, outline.Outlines); len(subfolder.Feeds)+len(subfolder.Folders) > 0 {
			folder.Folders = append(folder.Folders, subfolder)
		}
	}
	return folder
}

func Parse(r io.Reader) (Folder, error) {
	val := new(opml)
	decoder := xml.NewDecoder(r)
	decoder.Entity = xml.HTMLEntity
	decoder.Strict = false
	decoder.CharsetReader = charset.NewReaderLabel

	err := decoder.Decode(&val)
	if err != nil {
		return Folder{}, fmt.Errorf("parse: %w", err)
	}
	return buildFolder("", val.Outlines), nil
}
