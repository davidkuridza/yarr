package sanitizer

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const baseURL = "http://example.org/"

func readFixture(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path) //nolint:gosec
	if err != nil {
		t.Fatalf("unable to read fixture %q: %v", path, err)
	}
	return strings.TrimSuffix(string(data), "\n")
}

func TestSanitizeTestData(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("testdata/*.in.html")
	if err != nil {
		t.Fatal(err)
	}

	for _, file := range files {
		name := strings.TrimSuffix(filepath.Base(file), ".in.html")
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			raw := readFixture(t, file)
			want := readFixture(t, filepath.Join("testdata", name+".out.html"))
			have := Sanitize(baseURL, raw)

			if want != have {
				t.Errorf("Wrong output:\nwant: %s\nhave: %s", want, have)
			}
		})
	}
}

func TestSanitizeIframeWithoutHost(t *testing.T) {
	t.Parallel()

	// an empty host must not count as the same origin as a link without one
	for _, src := range []string{"///evil.example/x", "https:///evil.example/x", "https:evil.example/x"} {
		for _, base := range []string{"", "/post/1", "urn:uuid:1"} {
			if have := Sanitize(base, `<iframe src="`+src+`"></iframe>`); have != "" {
				t.Errorf("base %q, src %q: expected nothing, got %s", base, src, have)
			}
		}
	}
}
