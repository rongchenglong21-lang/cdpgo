//go:build windows

package browser

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func findChrome() (string, error) {
	paths := []string{
		os.ExpandEnv(`${LOCALAPPDATA}\Google\Chrome\Application\chrome.exe`),
		`C:\Program Files\Google\Chrome\Application\chrome.exe`,
		`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("chrome not found; tried: %s", strings.Join(paths, ", "))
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

// killByPort is a no-op on Windows — Chrome is always launched via direct exec, so cmd.Process is available.
func killByPort(port int) error {
	return fmt.Errorf("killByPort not supported on windows (use direct process kill)")
}
