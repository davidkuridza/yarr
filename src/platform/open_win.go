//go:build windows

package platform

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
)

func open(input string) *exec.Cmd {
	rundll32 := filepath.Join(os.Getenv("SYSTEMROOT"), "System32", "rundll32.exe")
	return exec.CommandContext(context.Background(), rundll32, "url.dll,FileProtocolHandler", input) //nolint:gosec
}
