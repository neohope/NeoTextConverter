//go:build !windows

package desktop

import (
	"fmt"
	"os/exec"
	"runtime"
)

// AttachParentConsole is a no-op on non-Windows platforms.
func AttachParentConsole() {}

// RunWindow returns false on non-Windows platforms so the caller falls back to browser mode.
func RunWindow(_, _ string) (bool, error) {
	return false, nil
}

// OpenInBrowser opens url in the system default browser.
func OpenInBrowser(url string) error {
	var cmd *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		cmd = exec.Command("open", url)
	default:
		cmd = exec.Command("xdg-open", url)
	}
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开浏览器: %w", err)
	}
	return nil
}
