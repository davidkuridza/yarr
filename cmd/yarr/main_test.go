package main

import (
	"flag"
	"testing"
)

func TestGetFlagEnv(t *testing.T) {
	for _, tc := range [...]struct {
		name     string
		env      string
		args     []string
		expected string
	}{
		{name: "unset variable", expected: "default"},
		{name: "variable", env: "from-env", expected: "from-env"},
		{name: "flag wins", env: "from-env", args: []string{"-x", "from-flag"}, expected: "from-flag"},
		{name: "empty flag wins", env: "from-env", args: []string{"-x", ""}, expected: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("YARR_TEST", tc.env)

			var got string
			fs := flag.NewFlagSet("yarr", flag.ContinueOnError)
			getFlagEnv(fs, &got, "x", "YARR_TEST", "default", "usage")
			if err := fs.Parse(tc.args); err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if usage := fs.Lookup("x").Usage; usage != "usage\nenv: YARR_TEST" {
				t.Errorf("got usage %q", usage)
			}
			if got != tc.expected {
				t.Errorf("got %q; want %q", got, tc.expected)
			}
			if def := fs.Lookup("x").DefValue; def != "default" {
				t.Errorf("got default %q; want %q", def, "default")
			}
		})
	}
}

func TestBasePath(t *testing.T) {
	t.Parallel()

	for path, want := range map[string]string{
		"":       "",
		"/":      "",
		"//":     "",
		"news":   "/news",
		"/news/": "/news",
		"/a/b/":  "/a/b",
	} {
		if got := basePath(path); got != want {
			t.Errorf("basePath(%q) = %q; want %q", path, got, want)
		}
	}
}
