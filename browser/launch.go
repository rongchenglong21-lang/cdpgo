package browser

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"sync"
	"time"
)

// LaunchOptions configures Chrome launch behavior.
type LaunchOptions struct {
	ChromePath     string
	Port           int
	Proxy          string
	UserDataDir    string
	Headless       bool
	NoFocus        bool
	StartMaximized bool
	DefaultArgs    bool
	ExtraArgs      []string
	StartTimeout   time.Duration
}

// LaunchOption applies a configuration to LaunchOptions.
type LaunchOption func(*LaunchOptions)

func WithChromePath(path string) LaunchOption {
	return func(o *LaunchOptions) { o.ChromePath = path }
}

// WithPort sets the CDP remote debugging port. Must be > 0; port 0 is not supported.
func WithPort(port int) LaunchOption          { return func(o *LaunchOptions) { o.Port = port } }
func WithProxy(proxy string) LaunchOption     { return func(o *LaunchOptions) { o.Proxy = proxy } }
func WithUserDataDir(dir string) LaunchOption { return func(o *LaunchOptions) { o.UserDataDir = dir } }
func WithHeadless(h bool) LaunchOption        { return func(o *LaunchOptions) { o.Headless = h } }
func WithNoFocus(n bool) LaunchOption         { return func(o *LaunchOptions) { o.NoFocus = n } }
func WithStartMaximized(m bool) LaunchOption {
	return func(o *LaunchOptions) { o.StartMaximized = m }
}

// WithDefaultArgs controls cdpgo's recommended stability and automation flags.
func WithDefaultArgs(enabled bool) LaunchOption {
	return func(o *LaunchOptions) { o.DefaultArgs = enabled }
}
func WithExtraArgs(args ...string) LaunchOption {
	return func(o *LaunchOptions) { o.ExtraArgs = args }
}
func WithStartTimeout(d time.Duration) LaunchOption {
	return func(o *LaunchOptions) { o.StartTimeout = d }
}

func defaultLaunchOptions() LaunchOptions {
	return LaunchOptions{
		Port:         9222,
		Headless:     true,
		NoFocus:      true,
		DefaultArgs:  true,
		StartTimeout: 30 * time.Second,
	}
}

// ChromeHandle represents a launched Chrome process.
type ChromeHandle struct {
	debugURL  string
	port      int
	cmd       *exec.Cmd
	tmpDir    string // temp user data dir, cleaned up on Close
	closeOnce sync.Once
}

// DebugURL returns the CDP debug URL.
func (h *ChromeHandle) DebugURL() string { return h.debugURL }

// Attach connects to the launched Chrome instance.
func (h *ChromeHandle) Attach(opts ...Option) (*CdpBrowser, error) {
	return Attach(h.debugURL, opts...)
}

// Close shuts down the Chrome process and cleans up temp dirs.
func (h *ChromeHandle) Close() error {
	var closeErr error
	h.closeOnce.Do(func() {
		var errs []error

		// Try CDP Browser.close first (works for all platforms including macOS open -g).
		cdpClosed := false
		b, err := Attach(h.debugURL)
		if err == nil {
			_, err = b.Session().Call("Browser.close", nil)
			b.Close()
			if err == nil {
				cdpClosed = true
				// Wait for Chrome to actually exit (poll CDP port).
				waitForCDPDown(h.port, 5*time.Second)
			}
		}

		// Kill process if we have one (direct exec, not macOS open -g).
		if h.cmd != nil && h.cmd.Process != nil {
			if !cdpClosed {
				if err := h.cmd.Process.Kill(); err != nil {
					errs = append(errs, fmt.Errorf("kill: %w", err))
				}
			}
			if err := h.cmd.Wait(); err != nil {
				// Ignore "signal: killed" — expected after Kill().
				var exitErr *exec.ExitError
				if !errors.As(err, &exitErr) {
					errs = append(errs, fmt.Errorf("wait: %w", err))
				}
			}
			h.cmd = nil
		} else if !cdpClosed {
			// macOS open -n -g: no cmd, CDP close failed — try killByPort.
			if err := killByPort(h.port); err != nil {
				errs = append(errs, fmt.Errorf("kill by port: %w", err))
			}
		}

		// Clean up temp user data dir.
		if h.tmpDir != "" {
			if err := os.RemoveAll(h.tmpDir); err != nil {
				errs = append(errs, fmt.Errorf("cleanup tmpdir: %w", err))
			}
			h.tmpDir = ""
		}

		closeErr = errors.Join(errs...)
	})
	return closeErr
}

// waitForCDPDown polls until the CDP port is no longer reachable.
func waitForCDPDown(port int, timeout time.Duration) {
	url := fmt.Sprintf("http://127.0.0.1:%d/json/version", port)
	client := &http.Client{Timeout: 1 * time.Second}
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err != nil {
			return // port down
		}
		resp.Body.Close()
		time.Sleep(200 * time.Millisecond)
	}
}

// Launch starts a Chrome instance with CDP enabled.
func Launch(opts ...LaunchOption) (*ChromeHandle, error) {
	o := defaultLaunchOptions()
	for _, fn := range opts {
		fn(&o)
	}
	if o.Port < 1 || o.Port > 65535 {
		return nil, fmt.Errorf("launch: port must be between 1 and 65535")
	}
	if o.StartTimeout <= 0 {
		return nil, fmt.Errorf("launch: start timeout must be positive")
	}

	// Find Chrome if not specified.
	chromePath := o.ChromePath
	if chromePath == "" {
		var err error
		chromePath, err = findChrome()
		if err != nil {
			return nil, fmt.Errorf("launch: %w", err)
		}
	}

	// Create temp user data dir if not specified.
	tmpDir := ""
	if o.UserDataDir == "" {
		var err error
		tmpDir, err = os.MkdirTemp("", "cdpgo-profile-*")
		if err != nil {
			return nil, fmt.Errorf("launch: create temp dir: %w", err)
		}
		o.UserDataDir = tmpDir
	}

	args := buildArgs(o)

	handle, err := launchPlatform(chromePath, args, o)
	if err != nil {
		if tmpDir != "" {
			os.RemoveAll(tmpDir)
		}
		return nil, fmt.Errorf("launch: %w", err)
	}
	handle.tmpDir = tmpDir

	// Wait for CDP to be ready.
	if err := waitForCDP(o.Port, o.StartTimeout); err != nil {
		handle.Close()
		return nil, fmt.Errorf("launch: CDP not ready: %w", err)
	}

	return handle, nil
}

// buildArgs constructs common Chrome command-line flags.
func buildArgs(o LaunchOptions) []string {
	args := []string{
		fmt.Sprintf("--remote-debugging-port=%d", o.Port),
	}
	if o.DefaultArgs {
		args = append(args,
			"--disable-background-timer-throttling",
			"--disable-renderer-backgrounding",
			"--disable-backgrounding-occluded-windows",
			"--disable-features=ProactiveTabFreezeAndDiscard,MemorySaver,CalculateNativeWinOcclusion",
			"--disable-blink-features=AutomationControlled",
			"--no-first-run",
			"--no-default-browser-check",
			"--disable-default-apps",
			"--disable-extensions",
			"--disable-background-networking",
			"--disable-sync",
			"--disable-translate",
			"--disable-popup-blocking",
			"--hide-crash-restore-bubble",
		)
	}

	if o.Headless {
		args = append(args, "--headless=new", "--disable-gpu")
	} else if o.StartMaximized {
		args = append(args, "--start-maximized")
	}
	if o.Proxy != "" {
		args = append(args, fmt.Sprintf("--proxy-server=%s", o.Proxy))
	}
	if o.UserDataDir != "" {
		args = append(args, fmt.Sprintf("--user-data-dir=%s", o.UserDataDir))
	}
	// Copy ExtraArgs to avoid mutating the caller's slice.
	if len(o.ExtraArgs) > 0 {
		extra := make([]string, len(o.ExtraArgs))
		copy(extra, o.ExtraArgs)
		args = append(args, extra...)
	}
	return args
}

// waitForCDP polls the debug endpoint until Chrome is ready.
func waitForCDP(port int, timeout time.Duration) error {
	url := fmt.Sprintf("http://127.0.0.1:%d/json/version", port)
	deadline := time.Now().Add(timeout)
	client := &http.Client{Timeout: 2 * time.Second}

	for time.Now().Before(deadline) {
		resp, err := client.Get(url)
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				return nil
			}
		}
		time.Sleep(200 * time.Millisecond)
	}
	return fmt.Errorf("timeout waiting for Chrome on port %d", port)
}
