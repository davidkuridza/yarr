//go:build linux || freebsd || openbsd

package platform

import (
	"context"
	"os/exec"
)

func open(input string) *exec.Cmd {
	return exec.CommandContext(context.Background(), "xdg-open", input) //nolint:gosec
}
