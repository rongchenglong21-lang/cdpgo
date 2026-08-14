//go:build linux

package browser

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

var linuxChromePaths = []string{
	"/usr/bin/google-chrome-stable",
	"/usr/bin/google-chrome",
	"/usr/bin/chromium-browser",
	"/usr/bin/chromium",
	"/snap/bin/chromium",
}

func findChrome() (string, error) {
	for _, p := range linuxChromePaths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("chrome not found; tried: %s", strings.Join(linuxChromePaths, ", "))
}

func launchPlatform(chromePath string, args []string, opts LaunchOptions) (*ChromeHandle, error) {
	if !opts.Headless && opts.NoFocus && !opts.StartMaximized {
		args = append(args, "--start-minimized")
	}

	cmd := exec.Command(chromePath, args...)
	cmd.Stdout = nil
	cmd.Stderr = nil
	if err := cmd.Start(); err != nil {
		return nil, fmt.Errorf("exec chrome: %w", err)
	}

	return &ChromeHandle{
		debugURL: fmt.Sprintf("http://127.0.0.1:%d", opts.Port),
		port:     opts.Port,
		cmd:      cmd,
	}, nil
}

// killByPort is a no-op on Linux — Chrome is always launched via direct exec, so cmd.Process is available.
func killByPort(port int) error {
	return fmt.Errorf("killByPort not supported on linux (use direct process kill)")
}
