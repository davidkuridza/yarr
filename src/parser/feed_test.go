package parser

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/expr-lang/expr"
)

func TestSniff(t *testing.T) {
	t.Parallel()

	testcases := []struct {
		input string
		want  feedProbe
	}{
		{
			`<?xml version="1.0"?><rdf:RDF xmlns:rdf="http://www.w3.org/1999/02/22-rdf-syntax-ns#"></rdf:RDF>`,
			feedProbe{feedType: "rdf", callback: ParseRDF},
		},
		{
			`<?xml version="1.0" encoding="ISO-8859-1"?><rss version="2.0"><channel></channel></rss>`,
			feedProbe{feedType: "rss", callback: ParseRSS, encoding: "iso-8859-1"},
		},
		{
			`<?xml version="1.0"?><rss version="2.0"><channel></channel></rss>`,
			feedProbe{feedType: "rss", callback: ParseRSS},
		},
		{
			`<?xml version="1.0" encoding="utf-8"?><feed xmlns="http://www.w3.org/2005/Atom"></feed>`,
			feedProbe{feedType: "atom", callback: ParseAtom, encoding: "utf-8"},
		},
		{
			`{}`,
			feedProbe{feedType: "json", callback: ParseJSON},
		},
		{
			"\uFEFF" + `<?xml version="1.0"?><rss version="2.0"><channel></channel></rss>`,
			feedProbe{feedType: "rss", callback: ParseRSS},
		},
		{
			"\xFE\xFF\x00" + `{}`,
			feedProbe{feedType: "json", callback: ParseJSON},
		},
		{
			`<!DOCTYPE html><html><head><title></title></head><body></body></html>`,
			feedProbe{},
		},
	}
	for _, testcase := range testcases {
		want := testcase.want
		have := sniff(testcase.input)
		if want.encoding != have.encoding || want.feedType != have.feedType {
			t.Errorf(
				"Invalid output\n---\n%s\n---\n\nwant=%#v\nhave=%#v",
				testcase.input,
				want,
				have,
			)
		}
	}
}

func TestParseCleanIllegalCharsInUTF8(t *testing.T) {
	t.Parallel()

	data := `
		<?xml version="1.0" encoding="UTF-8"?>
		<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
			<channel>
				<item>
					<title>` + "\a" + `title</title>
				</item>
			</channel>
		</rss>
	`
	feed, err := Parse(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Items) != 1 || feed.Items[0].Title != "title" {
		t.Fatalf("invalid feed, got: %v", feed)
	}
}

func TestParseCleanIllegalCharsInNonUTF8(t *testing.T) {
	t.Parallel()

	// echo привет | iconv -f utf8 -t cp1251 | hexdump -C
	data := `
		<?xml version="1.0" encoding="windows-1251"?>
		<rss version="2.0" xmlns:content="http://purl.org/rss/1.0/modules/content/">
			<channel>
				<item>
					<title>` + "\a \xef\xf0\xe8\xe2\xe5\xf2\x0a \a" + `</title>
				</item>
			</channel>
		</rss>
	`
	feed, err := Parse(strings.NewReader(data))
	if err != nil {
		t.Fatal(err)
	}
	if len(feed.Items) != 1 || feed.Items[0].Title != "привет" {
		t.Fatalf("invalid feed, got: %v", feed)
	}
}

// TestParseCases discovers every fixture under the "fixtures" directory and
// runs it as a subtest. Each fixture is a feed document (xml or json) whose
// leading comment block describes the case and lists assertions. The assertions
// are "@"-prefixed expressions evaluated with expr-lang against the parsed
// *Feed (exposed as the `feed` variable). The subtest name is the fixture path
// relative to "fixtures", e.g. "rss/basic.xml".
func TestParseCases(t *testing.T) {
	t.Parallel()

	const root = "fixtures"
	var files []string
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}
		if strings.HasSuffix(path, ".jsonc") {
			files = append(files, path)
		}
		if strings.HasSuffix(path, ".xml") {
			files = append(files, path)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("cannot walk %s: %v", root, err)
	}
	if len(files) == 0 {
		t.Fatalf("no testcase files found under %s", root)
	}

	for _, f := range files {
		name := strings.TrimPrefix(filepath.ToSlash(f), root+"/")
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			synctest.Test(t, func(t *testing.T) {
				runTestCaseFile(t, f)
			})
		})
	}
}

func runTestCaseFile(t *testing.T, path string) {
	data, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	comment, rest, ok := extractComment(string(data))
	if !ok {
		t.Fatalf("no leading comment block in %s", path)
	}
	assertions := extractAssertions(comment)

	var feed *Feed
	feed, err = ParseAndFix(strings.NewReader(rest), "", "")
	if err != nil {
		t.Fatalf("parse %s: %v", path, err)
	}

	env := map[string]any{
		"feed": feed,
		"time": map[string]any{
			"UTC":       time.UTC,
			"FixedZone": time.FixedZone,
			"Now":       time.Now,
			"Date": func(year, month, day, hour, minutes, sec, nsec int, loc *time.Location) time.Time {
				return time.Date(year, time.Month(month), day, hour, minutes, sec, 0, loc)
			},
		},
	}
	for _, assertion := range assertions {
		prg, cerr := expr.Compile(assertion, expr.Env(env))
		if cerr != nil {
			t.Fatalf("compile assertion %q: %v", assertion, cerr)
		}
		out, rerr := expr.Run(prg, env)
		if rerr != nil {
			t.Fatalf("run assertion %q: %v", assertion, rerr)
		}
		if passed, ok := out.(bool); !ok || !passed {
			t.Logf("feed=%#v\n", feed)
			t.Errorf("assertion failed: @ %s\n", assertion)
		}
	}
}

func extractComment(data string) (string, string, bool) {
	s := strings.TrimLeft(data, " \t\r\n\ufeff")
	switch {
	case strings.HasPrefix(s, "<!--"):
		end := strings.Index(s, "-->")
		if end < 0 {
			return "", "", false
		}
		return s[4:end], s[end+3:], true
	case strings.HasPrefix(s, "/*"):
		end := strings.Index(s, "*/")
		if end < 0 {
			return "", "", false
		}
		return s[2:end], s[end+2:], true
	}
	return "", "", false
}

func extractAssertions(comment string) []string {
	var assertions []string
	indicator := "@"
	for line := range strings.SplitSeq(comment, "\n") {
		trimmed := strings.TrimSpace(line)
		if trimmed == "" {
			continue
		}
		if expr, ok := strings.CutPrefix(trimmed, indicator); ok {
			assertions = append(assertions, strings.TrimSpace(expr))
			continue
		}
	}
	return assertions
}

func TestParseNotJSONFeed(t *testing.T) {
	t.Parallel()

	for _, doc := range []string{`{"error":"not found"}`, `{"version":"1.1","items":[]}`} {
		if _, err := Parse(strings.NewReader(doc)); !errors.Is(err, ErrUnknownFormat) {
			t.Errorf("%s: got error %v; want %v", doc, err, ErrUnknownFormat)
		}
	}
}

func TestParseAndFixBadURLKeepsFeed(t *testing.T) {
	t.Parallel()

	const rss = `<?xml version="1.0"?><rss version="2.0"><channel><title>t</title>` +
		`<link>http://example.com/</link>` +
		`<item><title>bad</title><link>http://example.com/%zz</link></item>` +
		`<item><title>good</title><link>/b</link></item></channel></rss>`

	feed, err := ParseAndFix(strings.NewReader(rss), "http://example.com", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(feed.Items) != 2 {
		t.Fatalf("got %d items; want 2", len(feed.Items))
	}
}

func parseRSS(t *testing.T, items string) []Item {
	t.Helper()

	rss := `<?xml version="1.0"?><rss version="2.0" xmlns:feedburner="http://rssnamespace.org/feedburner/ext/1.0">` +
		`<channel><link>http://example.com/</link>` + items + `</channel></rss>`
	feed, err := ParseAndFix(strings.NewReader(rss), "http://example.com", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	return feed.Items
}

func TestParseAndFixUndatedGUIDIsStable(t *testing.T) {
	t.Parallel()

	synctest.Test(t, func(t *testing.T) {
		const item = `<item><title>T</title><description>C</description>` +
			`<enclosure url="http://example.com/a.mp3" type="audio/mpeg"/></item>`
		// sha256 of "T;;C;;http://example.com/a.mp3": changing it adds stored articles again
		const want = "ffd5563730713ba61cb7610c15703f7dace717814283f2e1c375bba0fbf76a4e"

		first := parseRSS(t, item)[0]
		time.Sleep(time.Hour)
		second := parseRSS(t, item)[0]

		if first.GUID != want || second.GUID != want {
			t.Errorf("got GUIDs %s and %s; want %s", first.GUID, second.GUID, want)
		}
		if second.Date.IsZero() {
			t.Error("date was not filled in")
		}

		afterBadLink := parseRSS(t, `<item><title>bad</title><link>http://example.com/%zz</link></item>`+item)[1]
		if afterBadLink.GUID != want {
			t.Errorf("after a bad link got GUID %s; want %s", afterBadLink.GUID, want)
		}
	})
}

func TestParseAndFixRelativeMediaURL(t *testing.T) {
	t.Parallel()

	const rss = `<?xml version="1.0"?><rss version="2.0"><channel><link>http://site.test/</link>` +
		`<item><title>T</title><description>C</description>` +
		`<enclosure url="a.mp3" type="audio/mpeg"/></item></channel></rss>`
	feed, err := ParseAndFix(strings.NewReader(rss), "http://h.test/dir/feed.xml", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	item := feed.Items[0]

	if got, want := item.MediaLinks[0].URL, "http://h.test/dir/a.mp3"; got != want {
		t.Errorf("got media URL %q; want %q", got, want)
	}
	// sha256 of "T;;C;;a.mp3", the URL as written: changing it adds stored articles again
	if want := "f1420a26c625911fb2064bd4607a820f9fde37107773acde067d7ee74eff70ba"; item.GUID != want {
		t.Errorf("got GUID %s; want %s", item.GUID, want)
	}
}

func TestParseFeedName(t *testing.T) {
	t.Parallel()

	const atom = `<?xml version="1.0"?><feed xmlns="http://www.w3.org/2005/Atom">%s</feed>`
	for name, tc := range map[string]struct{ feed, want string }{
		"rss entities": {
			`<?xml version="1.0"?><rss version="2.0"><channel><title>Caf&amp;eacute; &amp;amp; co</title></channel></rss>`,
			"Café & co",
		},
		"json entities": {`{"version":"https://jsonfeed.org/version/1.1","title":"Caf&eacute; &amp; co"}`, "Café & co"},
		"atom text tag": {fmt.Sprintf(atom, `<title>The &lt;video&gt; Blog</title>`), "The <video> Blog"},
		"atom html":     {fmt.Sprintf(atom, `<title type="html">The &lt;b&gt;bold&lt;/b&gt; Blog</title>`), "The bold Blog"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			feed, err := Parse(strings.NewReader(tc.feed))
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if feed.Title != tc.want {
				t.Errorf("got title %q; want %q", feed.Title, tc.want)
			}
		})
	}
}

func TestParseAndFixUndatedGUIDIsDistinct(t *testing.T) {
	t.Parallel()

	const audio = `<enclosure url="http://example.com/%s.mp3" type="audio/mpeg"/>`
	testcases := map[string][2]string{
		"title":     {`<title>a</title>`, `<title>b</title>`},
		"content":   {`<description>a</description>`, `<description>b</description>`},
		"enclosure": {fmt.Sprintf(audio, "a"), fmt.Sprintf(audio, "b")},
	}
	for name, tc := range testcases {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			items := parseRSS(t, "<item>"+tc[0]+"</item><item>"+tc[1]+"</item>")
			if items[0].GUID == items[1].GUID {
				t.Errorf("both items got GUID %s", items[0].GUID)
			}
		})
	}
}

func TestParseAndFixDatedGUIDUnchanged(t *testing.T) {
	t.Parallel()

	items := parseRSS(t, `<item><title>T</title><description>C</description>`+
		`<pubDate>Fri, 02 Jan 2026 15:04:05 GMT</pubDate>`+
		`<feedburner:origLink>http://example.com/p</feedburner:origLink></item>`)

	// sha256 of "T;;2026-01-02T15:04:05Z;;http://example.com/p"
	const want = "e7568ec277dc6d7a523b8f34665f19285af0befc48f7a09c277ede58e4ae5610"
	if items[0].GUID != want {
		t.Errorf("got GUID %s; want %s", items[0].GUID, want)
	}
}

func TestParseAndFixReusedGUID(t *testing.T) {
	t.Parallel()

	item := func(title, link string) string {
		return "<item><guid>1</guid><title>" + title + "</title><link>" + link + "</link></item>"
	}
	guids := func(t *testing.T, items ...string) []string {
		t.Helper()
		parsed := parseRSS(t, strings.Join(items, ""))
		out := make([]string, 0, len(parsed))
		for _, i := range parsed {
			out = append(out, i.GUID)
		}
		return out
	}

	t.Run("different links", func(t *testing.T) {
		t.Parallel()

		before := guids(t, item("a", "/a"), item("a", "/b"))
		if before[0] == before[1] {
			t.Fatalf("both items got GUID %s", before[0])
		}
		// sha256 of "1;;/a": changing it adds stored articles again
		if want := "930e7cfd591e99ee293876b4f2b0ecd1f464f3d4b30c9fad2bfbc1a64a7e3a1d"; before[0] != want {
			t.Errorf("got GUID %s; want %s", before[0], want)
		}
		after := guids(t, item("new", "/new"), item("edited", "/a"), item("a", "/b"))
		if !slices.Equal(after[1:], before) {
			t.Errorf("got GUIDs %v after a new item and a new title; want %v", after[1:], before)
		}
	})

	t.Run("same link", func(t *testing.T) {
		t.Parallel()

		if got := guids(t, item("a updated", "/a"), item("a", "/a")); !slices.Equal(got, []string{"1", "1"}) {
			t.Errorf("got GUIDs %v; want the GUID unchanged", got)
		}
	})
}

func TestParseAndFixRelativeLinks(t *testing.T) {
	t.Parallel()

	parse := func(t *testing.T, site, items string) *Feed {
		t.Helper()

		rss := `<?xml version="1.0"?><rss version="2.0"><channel>` + site + items + `</channel></rss>`
		feed, err := ParseAndFix(strings.NewReader(rss), "http://h.test/feed.xml", "")
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return feed
	}

	const items = `<item><link>p1</link></item><item><link>http://h.test/%zz</link></item><item><link>/p2</link></item>`
	for _, tc := range []struct {
		name, site, first, last string
	}{
		{"relative site", `<link>/blog/</link>`, "http://h.test/blog/p1", "http://h.test/p2"},
		{"no site", "", "http://h.test/p1", "http://h.test/p2"},
		{"bad site", `<link>http://%zz</link>`, "http://h.test/p1", "http://h.test/p2"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := parse(t, tc.site, items).Items
			if got[0].URL != tc.first || got[2].URL != tc.last {
				t.Errorf("got URLs %q and %q; want %q and %q", got[0].URL, got[2].URL, tc.first, tc.last)
			}
			if got[1].URL != "http://h.test/%zz" {
				t.Errorf("got bad URL %q; want it unchanged", got[1].URL)
			}
		})
	}

	// These IDs were generated before links were resolved: a change adds stored articles again.
	for _, tc := range []struct {
		name, site, guid string
	}{
		{"relative site", `<link>/blog/</link>`, "79998e94725918a29b3f733b57589ccac43b641b8f02f8f9d7fc9d4531997fc8"},
		{"no site", "", "82ab5f02bd0c48980739f32651366547ded6317b67b3cde08c4de053627bec77"},
		{"bad site", `<link>http://%zz</link>`, "82ab5f02bd0c48980739f32651366547ded6317b67b3cde08c4de053627bec77"},
	} {
		t.Run("no link, "+tc.name, func(t *testing.T) {
			t.Parallel()

			item := `<item><title>t</title><pubDate>Mon, 02 Jan 2006 15:04:05 GMT</pubDate></item>`
			if got := parse(t, tc.site, item).Items[0].GUID; got != tc.guid {
				t.Errorf("got GUID %s; want %s", got, tc.guid)
			}
		})
	}
}
