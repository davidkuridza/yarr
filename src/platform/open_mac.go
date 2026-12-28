//go:build darwin

package platform

import (
	"context"
	"os/exec"
)

func open(input string) *exec.Cmd {
	return exec.CommandContext(context.Background(), "open", input) //nolint:gosec
}
