package parser

import (
	"bytes"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"html"
	"io"
	"log/slog"
	"net/url"
	"slices"
	"strings"
	"time"

	"golang.org/x/net/html/charset"

	"github.com/davidkuridza/yarr/src/content/htmlutil"
)

var ErrUnknownFormat = errors.New("unknown feed format")

type feedProbe struct {
	feedType string
	callback func(r io.Reader) (*Feed, error)
	encoding string
}

func sniff(lookup string) feedProbe {
	var out feedProbe
	lookup = strings.TrimSpace(lookup)
	lookup = strings.TrimLeft(lookup, "\x00\uFEFF\uFFFD")

	if len(lookup) == 0 {
		return out
	}

	switch lookup[0] {
	case '<':
		decoder := xmlDecoder(strings.NewReader(lookup))
		for {
			token, _ := decoder.Token()
			if token == nil {
				break
			}

			// check <?xml encoding="ENCODING" ?>
			if el, ok := token.(xml.ProcInst); ok && el.Target == "xml" {
				out.encoding = strings.ToLower(procInst("encoding", string(el.Inst)))
			}

			if el, ok := token.(xml.StartElement); ok {
				switch el.Name.Local {
				case "rss":
					out.feedType = "rss"
					out.callback = ParseRSS
					return out
				case "RDF":
					out.feedType = "rdf"
					out.callback = ParseRDF
					return out
				case "feed":
					out.feedType = "atom"
					out.callback = ParseAtom
					return out
				}
			}
		}
	case '{':
		out.feedType = "json"
		out.callback = ParseJSON
		return out
	}
	return out
}

func Parse(r io.Reader) (*Feed, error) {
	return ParseWithEncoding(r, "")
}

func ParseWithEncoding(r io.Reader, fallbackEncoding string) (*Feed, error) {
	lookup := make([]byte, 2048)
	n, err := io.ReadFull(r, lookup)
	switch {
	case errors.Is(err, io.ErrUnexpectedEOF):
		lookup = lookup[:n]
	case err != nil:
		return nil, fmt.Errorf("parse with encoding: read full: %w", err)
	}

	out := sniff(string(lookup))

	// A feed may have a long prolog before the root element, for example a
	// stylesheet with a base64-encoded data URI. In that case read one more
	// chunk, since the root element may be just past the first lookup window.
	if out.feedType == "" &&
		bytes.Contains(lookup, []byte("<?xml")) &&
		bytes.Contains(lookup, []byte("<?xml-stylesheet")) {
		extra := make([]byte, 2048)
		n, err := io.ReadFull(r, extra)
		switch {
		case err == io.ErrUnexpectedEOF:
			extra = extra[:n]
		case err == io.EOF:
			extra = nil
		case err != nil:
			return nil, fmt.Errorf("parse with encoding: read full: %w", err)
		}
		lookup = slices.Concat(lookup, extra)
		out = sniff(string(lookup))
	}

	if out.feedType == "" {
		return nil, ErrUnknownFormat
	}

	r = io.MultiReader(bytes.NewReader(lookup), r)

	if out.encoding == "" && fallbackEncoding != "" {
		r, err = charset.NewReaderLabel(fallbackEncoding, r)
		if err != nil {
			return nil, fmt.Errorf("parse with encoding: new reader label: %w", err)
		}
	}

	if (out.feedType != "json") && (out.encoding == "" || out.encoding == "utf-8") {
		// XML decoder will not rely on custom CharsetReader (see `xmlDecoder`)
		// to handle invalid xml characters.
		// Assume input is already UTF-8 and do the cleanup here.
		r = NewSafeXMLReader(r)
	}

	feed, err := out.callback(r)
	if feed != nil {
		feed.cleanup()
	}
	return feed, err
}

func ParseAndFix(r io.Reader, baseURL, fallbackEncoding string) (*Feed, error) {
	feed, err := ParseWithEncoding(r, fallbackEncoding)
	if err != nil {
		return nil, err
	}
	feed.SetUniqueGUIDs()
	if err := feed.TranslateURLs(baseURL); err != nil {
		slog.Warn("parse feed: translate urls", "url", baseURL, "error", err)
	}
	feed.SetMissingGUIDs()
	feed.translateMediaURLs(baseURL)
	feed.SetMissingDatesTo(time.Now())
	return feed, nil
}

func (feed *Feed) cleanup() {
	feed.Title = strings.TrimSpace(html.UnescapeString(feed.Title))
	feed.SiteURL = strings.TrimSpace(feed.SiteURL)

	for i, item := range feed.Items {
		feed.Items[i].GUID = strings.TrimSpace(item.GUID)
		feed.Items[i].URL = strings.TrimSpace(item.URL)
		feed.Items[i].Title = strings.TrimSpace(htmlutil.ExtractText(item.Title))
		feed.Items[i].Content = strings.TrimSpace(item.Content)

		if len(feed.Items[i].MediaLinks) > 0 {
			seen := make(map[string]bool, len(item.MediaLinks))
			mediaLinks := make([]MediaLink, 0, len(item.MediaLinks))
			for _, link := range item.MediaLinks {
				if strings.Contains(item.Content, link.URL) || seen[link.URL] {
					continue
				}
				seen[link.URL] = true
				mediaLinks = append(mediaLinks, link)
			}
			feed.Items[i].MediaLinks = mediaLinks
		}
	}
}

func (feed *Feed) SetMissingDatesTo(newdate time.Time) {
	for i, item := range feed.Items {
		if item.Date.IsZero() {
			feed.Items[i].Date = newdate
		}
	}
}

func (feed *Feed) TranslateURLs(base string) error {
	baseUrl, err := url.Parse(base)
	if err != nil {
		return fmt.Errorf("failed to parse base url: %#v", base)
	}
	var errs []error
	noLink, itemBase := "", baseUrl
	if siteUrl, err := url.Parse(feed.SiteURL); err != nil {
		errs = append(errs, fmt.Errorf("failed to parse feed url: %#v", feed.SiteURL))
	} else {
		noLink = siteUrl.ResolveReference(&url.URL{}).String()
		itemBase = baseUrl.ResolveReference(siteUrl)
		feed.SiteURL = itemBase.String()
	}
	for idx, item := range feed.Items {
		if item.URL == "" {
			feed.Items[idx].URL = noLink
			continue
		}
		itemUrl, err := url.Parse(item.URL)
		if err != nil {
			errs = append(errs, fmt.Errorf("failed to parse item url: %#v", item.URL))
			continue
		}
		feed.Items[idx].URL = itemBase.ResolveReference(itemUrl).String()
	}
	return errors.Join(errs...)
}

func (feed *Feed) translateMediaURLs(base string) {
	baseUrl, err := url.Parse(base)
	if err != nil {
		return
	}
	for _, item := range feed.Items {
		for i, link := range item.MediaLinks {
			if u, err := url.Parse(link.URL); err == nil && !u.IsAbs() {
				item.MediaLinks[i].URL = baseUrl.ResolveReference(u).String()
			}
		}
	}
}

func (feed *Feed) SetUniqueGUIDs() {
	links := make(map[string]string)
	reused := make(map[string]bool)
	for _, item := range feed.Items {
		if item.GUID == "" {
			continue
		}
		link, ok := links[item.GUID]
		if !ok {
			links[item.GUID] = item.URL
		} else if link != item.URL {
			reused[item.GUID] = true
		}
	}
	for i, item := range feed.Items {
		if reused[item.GUID] {
			id := item.GUID + ";;" + item.URL
			feed.Items[i].GUID = fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
		}
	}
}

func (feed *Feed) SetMissingGUIDs() {
	for i, item := range feed.Items {
		if item.GUID == "" {
			parts := []string{item.Title, item.Date.Format(time.RFC3339), item.URL}
			if item.Date.IsZero() {
				parts = []string{item.Title, item.Content}
				for _, link := range item.MediaLinks {
					parts = append(parts, link.URL)
				}
			}
			id := strings.Join(parts, ";;")
			feed.Items[i].GUID = fmt.Sprintf("%x", sha256.Sum256([]byte(id)))
		}
	}
}
