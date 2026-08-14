//go:build darwin

package browser

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

var darwinChromePaths = []string{
	"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
	"/Applications/Google Chrome Canary.app/Contents/MacOS/Google Chrome Canary",
	"/Applications/Chromium.app/Contents/MacOS/Chromium",
}

func findChrome() (string, error) {
	for _, p := range darwinChromePaths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("chrome not found; tried: %s", strings.Join(darwinChromePaths, ", "))
}

func launchPlatform(chromePath string, args []string, opts LaunchOptions) (*ChromeHandle, error) {
	handle := &ChromeHandle{
		debugURL: fmt.Sprintf("http://127.0.0.1:%d", opts.Port),
		port:     opts.Port,
	}

	if !opts.Headless && opts.NoFocus && !opts.StartMaximized {
		// Use `open -n -g -a <app> --args ...` to launch a new instance without stealing focus.
		// -n: open a new instance even if one is already running
		// -g: do not bring to foreground
		appPath := chromeAppPath(chromePath)
		openArgs := []string{"-n", "-g", "-a", appPath, "--args"}
		openArgs = append(openArgs, args...)

		cmd := exec.Command("open", openArgs...)
		if err := cmd.Run(); err != nil {
			return nil, fmt.Errorf("open -ng: %w", err)
		}
		// open -ng detaches; cmd.Process points to `open`, not Chrome.
		// handle.cmd is nil — Close() uses CDP Browser.close.
		return handle, nil
	}

	// Direct exec (headless, or headed without NoFocus).
	cmd := exec.Command(chromePath, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("exec chrome: %w", err)
	}
	handle.cmd = cmd
	return handle, nil
}

// chromeAppPath converts a binary path to the .app bundle path for `open -a`.
func chromeAppPath(binaryPath string) string {
	// If it's already an .app path, return it.
	if strings.HasSuffix(binaryPath, ".app") {
		return binaryPath
	}
	// Walk up to find .app: /Applications/Google Chrome.app/Contents/MacOS/Google Chrome
	dir := binaryPath
	for {
		dir = filepath.Dir(dir)
		if dir == "/" || dir == "." {
			break
		}
		if strings.HasSuffix(dir, ".app") {
			return dir
		}
	}
	// Fallback: return as-is (open will try to find it).
	return binaryPath
}

// killByPort finds and kills processes listening on the given port (macOS only).
func killByPort(port int) error {
	out, err := exec.Command("lsof", "-ti", fmt.Sprintf(":%d", port)).Output()
	if err != nil {
		return fmt.Errorf("lsof port %d: %w", port, err)
	}
	pids := strings.Fields(strings.TrimSpace(string(out)))
	if len(pids) == 0 {
		return nil
	}
	return exec.Command("kill", pids...).Run()
}
