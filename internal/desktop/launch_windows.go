//go:build windows

package desktop

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"syscall"

	webview2 "github.com/jchv/go-webview2"
)

var (
	kernel32               = syscall.NewLazyDLL("kernel32.dll")
	procAttachConsole      = kernel32.NewProc("AttachConsole")
	procSetConsoleOutputCP = kernel32.NewProc("SetConsoleOutputCP")
)

const (
	attachParentProcess = ^uint32(0) // (DWORD)-1
	cpUTF8              = 65001
)

// AttachParentConsole attaches stdout/stderr to the parent terminal when compiled with -H windowsgui.
// If launched by double-clicking in Explorer, there is no parent console and this is a safe no-op.
func AttachParentConsole() {
	r, _, _ := procAttachConsole.Call(uintptr(attachParentProcess))
	if r == 0 {
		return
	}
	_, _, _ = procSetConsoleOutputCP.Call(uintptr(cpUTF8))
	if f, err := os.OpenFile("CONOUT$", os.O_WRONLY, 0); err == nil {
		os.Stdout = f
		os.Stderr = f
	}
	if f, err := os.OpenFile("CONIN$", os.O_RDONLY, 0); err == nil {
		os.Stdin = f
	}
}

// RunWindow opens a native WebView2 desktop window pointing at url and blocks until closed.
// Returns usedNative=true if a native WebView2 window was created and ran; otherwise false so
// the caller can fall back to browser mode.
func RunWindow(url, title string) (usedNative bool, err error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	dataPath := resolveWebViewDataPath()
	w := webview2.NewWithOptions(webview2.WebViewOptions{
		Debug:     false,
		DataPath:  dataPath,
		AutoFocus: true,
		WindowOptions: webview2.WindowOptions{
			Title:  title,
			Width:  1320,
			Height: 860,
			IconId: 1,
			Center: true,
		},
	})
	if w == nil {
		return false, fmt.Errorf("WebView2 初始化失败")
	}
	defer w.Destroy()

	w.Navigate(url)
	w.Run()
	return true, nil
}

// OpenInBrowser opens url in Edge app mode or the default system browser as a fallback.
func OpenInBrowser(url string) error {
	if browserExe := findAppBrowser(); browserExe != "" {
		cmd := exec.Command(
			browserExe,
			"--app="+url,
			"--new-window",
			"--window-size=1320,860",
		)
		if err := cmd.Start(); err == nil {
			return nil
		}
	}

	cmd := exec.Command("rundll32", "url.dll,FileProtocolHandler", url)
	if err := cmd.Start(); err != nil {
		return fmt.Errorf("无法打开浏览器: %w", err)
	}
	return nil
}

func resolveWebViewDataPath() string {
	if base, err := os.UserCacheDir(); err == nil && base != "" {
		dir := filepath.Join(base, "TextConverter", "WebView2")
		if mkErr := os.MkdirAll(dir, 0o755); mkErr == nil {
			return dir
		}
	}
	return filepath.Join(os.TempDir(), "TextConverter.WebView2")
}

func findAppBrowser() string {
	candidates := []string{
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Microsoft", "Edge", "Application", "msedge.exe"),
		filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
		filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
	}
	for _, p := range candidates {
		if p == "" {
			continue
		}
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p
		}
	}
	return ""
}
