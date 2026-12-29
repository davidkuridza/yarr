package main

import (
	"flag"
	"strings"
	"testing"
)

func TestPasswordFromAuthfile(t *testing.T) {
	t.Parallel()

	for _, tc := range [...]struct {
		authfile         string
		expectedUsername string
		expectedPassword string
		expectedError    bool
	}{
		{
			authfile:         "username:password",
			expectedUsername: "username",
			expectedPassword: "password",
			expectedError:    false,
		},
		{
			authfile:      "username-and-no-password",
			expectedError: true,
		},
		{
			authfile:         "username:password:with:columns",
			expectedUsername: "username",
			expectedPassword: "password:with:columns",
			expectedError:    false,
		},
		{
			authfile:      "",
			expectedError: true,
		},
		{
			authfile:      "   :   ",
			expectedError: true,
		},
	} {
		t.Run(tc.authfile, func(t *testing.T) {
			t.Parallel()

			username, password, err := parseAuthfile(strings.NewReader(tc.authfile))
			if tc.expectedUsername != username {
				t.Errorf("expected username %q, got %q", tc.expectedUsername, username)
			}
			if tc.expectedPassword != password {
				t.Errorf("expected password %q, got %q", tc.expectedPassword, password)
			}
			if tc.expectedError && err == nil {
				t.Errorf("expected error, got nil")
			} else if !tc.expectedError && err != nil {
				t.Errorf("unexpected error: %v", err)
			}
		})
	}
}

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
