package network

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// ErrPopupCaptureActive means another high-level popup capture currently owns
// the browser-level auto-attach state for the same browser connection.
var ErrPopupCaptureActive = errors.New("popup capture is already active for this browser")

// PageCapture owns a tab and its network listener. Close must be called when
// the capture is no longer needed; it stops the listener before closing the tab.
type PageCapture struct {
	Tab      *tab.CdpTab
	Listener *CdpListener

	browser           *browser.CdpBrowser
	disableAutoAttach bool
	release           func()
	closeOnce         sync.Once
	closeErr          error
}

// C returns the captured request/response stream.
func (c *PageCapture) C() <-chan Intercepted {
	if c == nil || c.Listener == nil {
		return nil
	}
	return c.Listener.C()
}

// Done closes when the underlying network listener stops.
func (c *PageCapture) Done() <-chan struct{} {
	if c == nil || c.Listener == nil {
		return nil
	}
	return c.Listener.Done()
}

// Err returns the network listener's terminal error.
func (c *PageCapture) Err() error {
	if c == nil || c.Listener == nil {
		return nil
	}
	return c.Listener.Err()
}

// Close stops the listener, closes the owned target, then releases any
// browser-level auto-attach state. It is safe to call more than once.
func (c *PageCapture) Close() error {
	if c == nil {
		return nil
	}
	c.closeOnce.Do(func() {
		var errs []error
		if c.Listener != nil {
			c.Listener.Stop()
		}
		if c.browser != nil && c.Tab != nil {
			if err := tab.Close(c.browser, c.Tab.TargetID()); err != nil {
				errs = append(errs, fmt.Errorf("close captured tab: %w", err))
			}
		}
		if c.disableAutoAttach && c.browser != nil {
			if err := tab.SetAutoAttach(c.browser, false, false); err != nil {
				errs = append(errs, fmt.Errorf("disable auto-attach: %w", err))
			}
		}
		if c.release != nil {
			c.release()
			c.release = nil
		}
		c.closeErr = errors.Join(errs...)
	})
	return c.closeErr
}

// OpenAndListen creates an about:blank tab, installs the network listener, and
// only then navigates to targetURL. Requests from the initial target navigation
// are therefore observable by the returned capture.
func OpenAndListen(
	b *browser.CdpBrowser,
	targetURL string,
	m match.Matcher,
	opts ...Option,
) (*PageCapture, error) {
	return OpenAndListenContext(context.Background(), b, targetURL, m, opts...)
}

// OpenAndListenContext is OpenAndListen with a caller-owned navigation context.
func OpenAndListenContext(
	ctx context.Context,
	b *browser.CdpBrowser,
	targetURL string,
	m match.Matcher,
	opts ...Option,
) (*PageCapture, error) {
	return openAndListen(ctx, b, targetURL, false, false, m, opts...)
}

// OpenWindowAndListen is OpenAndListen for a separate top-level Chrome window.
// background asks Chrome not to activate the newly created window.
func OpenWindowAndListen(
	b *browser.CdpBrowser,
	targetURL string,
	background bool,
	m match.Matcher,
	opts ...Option,
) (*PageCapture, error) {
	return OpenWindowAndListenContext(context.Background(), b, targetURL, background, m, opts...)
}

// OpenWindowAndListenContext is OpenWindowAndListen with a caller-owned
// navigation context.
func OpenWindowAndListenContext(
	ctx context.Context,
	b *browser.CdpBrowser,
	targetURL string,
	background bool,
	m match.Matcher,
	opts ...Option,
) (*PageCapture, error) {
	return openAndListen(ctx, b, targetURL, true, background, m, opts...)
}

func openAndListen(
	ctx context.Context,
	b *browser.CdpBrowser,
	targetURL string,
	newWindow bool,
	background bool,
	m match.Matcher,
	opts ...Option,
) (*PageCapture, error) {
	if ctx == nil {
		return nil, fmt.Errorf("open and listen: nil context")
	}
	if b == nil {
		return nil, fmt.Errorf("open and listen: nil browser")
	}
	if strings.TrimSpace(targetURL) == "" {
		return nil, fmt.Errorf("open and listen: empty target URL")
	}

	var (
		t   *tab.CdpTab
		err error
	)
	if newWindow {
		t, err = tab.OpenInNewWindow(b, "about:blank", background)
	} else {
		t, err = tab.Open(b, "about:blank")
	}
	if err != nil {
		return nil, fmt.Errorf("open and listen: create blank target: %w", err)
	}

	listener, err := Listen(t, m, opts...)
	if err != nil {
		_ = tab.Close(b, t.TargetID())
		return nil, fmt.Errorf("open and listen: install listener: %w", err)
	}
	capture := &PageCapture{Tab: t, Listener: listener, browser: b}

	if _, err := tab.NavigateWithResultContext(ctx, t, targetURL); err != nil {
		_ = capture.Close()
		return nil, fmt.Errorf("open and listen: navigate: %w", err)
	}
	return capture, nil
}

var popupCaptureOwners sync.Map // *browser.CdpBrowser -> struct{}

// CapturePopup atomically arms browser-level auto-attach, runs trigger on a
// goroutine, captures the first frozen page target, installs Network before the
// target is resumed, and finally enables Runtime. The returned PageCapture owns
// the auto-attach session and must be closed before starting another popup
// capture on the same browser.
func CapturePopup(
	ctx context.Context,
	b *browser.CdpBrowser,
	m match.Matcher,
	trigger func() error,
	opts ...Option,
) (*PageCapture, error) {
	if ctx == nil {
		return nil, fmt.Errorf("capture popup: nil context")
	}
	if b == nil {
		return nil, fmt.Errorf("capture popup: nil browser")
	}
	if m == nil {
		return nil, fmt.Errorf("capture popup: nil matcher")
	}
	if trigger == nil {
		return nil, fmt.Errorf("capture popup: nil trigger")
	}
	o := defaultOpts()
	for _, fn := range opts {
		fn(o)
	}
	if o.bufferSize < 0 {
		return nil, fmt.Errorf("capture popup: buffer size must not be negative")
	}

	if _, loaded := popupCaptureOwners.LoadOrStore(b, struct{}{}); loaded {
		return nil, ErrPopupCaptureActive
	}
	releaseOwner := sync.OnceFunc(func() { popupCaptureOwners.Delete(b) })

	attachedCh := make(chan tab.AttachedTarget, 1)
	off := tab.OnAttachedToTarget(b, func(at tab.AttachedTarget) {
		if at.Type != "page" || !at.WaitingForDebugger {
			return
		}
		select {
		case attachedCh <- at:
		default:
		}
	})
	armed := false
	cleanupArm := func() {
		off()
		if armed {
			_ = tab.SetAutoAttach(b, false, false)
		}
		releaseOwner()
	}
	if err := tab.SetAutoAttach(b, true, true); err != nil {
		cleanupArm()
		return nil, fmt.Errorf("capture popup: enable auto-attach: %w", err)
	}
	armed = true

	triggerDone := make(chan error, 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				triggerDone <- fmt.Errorf("trigger panic: %v", recovered)
			}
		}()
		triggerDone <- trigger()
	}()

	var (
		attached       tab.AttachedTarget
		triggerPending = true
	)
	for attached.TargetID == "" {
		select {
		case attached = <-attachedCh:
		case err := <-triggerDone:
			triggerPending = false
			if err != nil {
				cleanupArm()
				return nil, fmt.Errorf("capture popup: trigger: %w", err)
			}
		case <-ctx.Done():
			cleanupArm()
			return nil, fmt.Errorf("capture popup: wait target: %w", ctx.Err())
		case <-b.Done():
			off()
			releaseOwner()
			return nil, fmt.Errorf("capture popup: browser closed: %w", browserTerminalError(b))
		}
	}
	off()

	popup, err := tab.NewFromAttached(b, attached.TargetID, attached.SessionID)
	if err != nil {
		_ = tab.Close(b, attached.TargetID)
		_ = tab.SetAutoAttach(b, false, false)
		releaseOwner()
		return nil, fmt.Errorf("capture popup: wrap target: %w", err)
	}

	listener, err := ListenFrozen(popup, m, opts...)
	if err != nil {
		_ = tab.Close(b, popup.TargetID())
		_ = tab.SetAutoAttach(b, false, false)
		releaseOwner()
		return nil, fmt.Errorf("capture popup: install listener: %w", err)
	}
	capture := &PageCapture{
		Tab:               popup,
		Listener:          listener,
		browser:           b,
		disableAutoAttach: true,
		release:           releaseOwner,
	}
	fail := func(stage string, err error) (*PageCapture, error) {
		_ = capture.Close()
		return nil, fmt.Errorf("capture popup: %s: %w", stage, err)
	}

	// Keep autoAttach enabled so the child session remains valid, but stop
	// freezing any frames/targets created while the popup starts loading.
	if err := tab.SetAutoAttach(b, true, false); err != nil {
		return fail("stop freezing", err)
	}
	if err := tab.RunIfWaitingForDebugger(popup); err != nil {
		return fail("resume target", err)
	}
	if err := tab.EnableRuntime(popup); err != nil {
		return fail("enable runtime", err)
	}

	if triggerPending {
		select {
		case err := <-triggerDone:
			if err != nil {
				return fail("trigger", err)
			}
		case <-ctx.Done():
			return fail("wait trigger", ctx.Err())
		case <-b.Done():
			return fail("browser closed", browserTerminalError(b))
		}
	}
	return capture, nil
}

func browserTerminalError(b *browser.CdpBrowser) error {
	if b != nil && b.Session() != nil {
		if err := b.Session().Err(); err != nil {
			return err
		}
	}
	return errors.New("browser session closed")
}
