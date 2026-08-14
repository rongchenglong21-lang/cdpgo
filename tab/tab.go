package tab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/conn"
	"github.com/rongchenglong21-lang/cdpgo/protocol"
)

// CdpTab represents an attached tab page.
type CdpTab struct {
	targetID  string
	sessionID string
	session   *protocol.CdpSession
	// execContextID 非 0 时，js.Eval 走该执行上下文（同站 iframe / createIsolatedWorld）。
	execContextID atomic.Int64
}

// TargetID returns the target ID.
func (t *CdpTab) TargetID() string {
	return t.targetID
}

// SessionID returns the CDP session ID.
func (t *CdpTab) SessionID() string {
	return t.sessionID
}

// Session returns the underlying protocol session.
func (t *CdpTab) Session() *protocol.CdpSession {
	return t.session
}

// SetExecutionContextID 绑定 Runtime.evaluate 的 contextId；传 0 恢复默认主世界。
func (t *CdpTab) SetExecutionContextID(id int) {
	t.execContextID.Store(int64(id))
}

// ExecutionContextID 当前绑定的执行上下文；0 表示默认。
func (t *CdpTab) ExecutionContextID() int {
	return int(t.execContextID.Load())
}

// Call sends a CDP command scoped to this tab's session.
func (t *CdpTab) Call(method string, params any) (json.RawMessage, error) {
	return t.session.CallWithSession(t.sessionID, method, params)
}

// CallContext is Call with a caller-owned deadline. A deadline after the
// command was sent does not prove that Chrome did not execute it.
func (t *CdpTab) CallContext(ctx context.Context, method string, params any) (json.RawMessage, error) {
	return t.session.CallWithSessionContext(ctx, t.sessionID, method, params)
}

// CallAsync sends a CDP command scoped to this tab's session without waiting
// for the response (see protocol.CallAsyncWithSession). Ordering with other
// commands sent from the same goroutine is preserved.
func (t *CdpTab) CallAsync(method string, params any) error {
	return t.session.CallAsyncWithSession(t.sessionID, method, params)
}

// List returns page targets via Chrome DevTools HTTP `/json/list`.
// Note: this does NOT include OOPIF iframe targets. For cross-origin iframes
// use SetDiscoverTargets + GetTargets (CDP Target domain) instead.
func List(b *browser.CdpBrowser, opts ...Option) ([]TargetInfo, error) {
	o := defaultTabOptions()
	for _, fn := range opts {
		fn(o)
	}
	client := &http.Client{Timeout: o.httpTimeout}
	resp, err := client.Get(b.DebugURL() + "/json/list")
	if err != nil {
		return nil, fmt.Errorf("list targets: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("list targets: HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	var targets []TargetInfo
	if err := json.Unmarshal(body, &targets); err != nil {
		return nil, err
	}
	return targets, nil
}

// Open creates a new tab and navigates to the given URL.
func Open(b *browser.CdpBrowser, url string) (*CdpTab, error) {
	return createTarget(b, url, false, false)
}

// OpenInNewWindow creates a page in a separate Chrome window (same browser process).
// background=true avoids stealing focus when the window is created.
func OpenInNewWindow(b *browser.CdpBrowser, url string, background bool) (*CdpTab, error) {
	return createTarget(b, url, true, background)
}

func createTarget(b *browser.CdpBrowser, url string, newWindow, background bool) (*CdpTab, error) {
	params := map[string]any{"url": url}
	if newWindow {
		params["newWindow"] = true
		params["background"] = background
	}
	result, err := b.Session().Call("Target.createTarget", params)
	if err != nil {
		return nil, fmt.Errorf("create target: %w", err)
	}

	var created struct {
		TargetID string `json:"targetId"`
	}
	if err := json.Unmarshal(result, &created); err != nil {
		return nil, err
	}

	return AttachTo(b, created.TargetID)
}

// Close closes the specified tab.
func Close(b *browser.CdpBrowser, targetID string) error {
	_, err := b.Session().Call("Target.closeTarget", map[string]any{
		"targetId": targetID,
	})
	return err
}

// AttachTo attaches to an existing tab by target ID.
func AttachTo(b *browser.CdpBrowser, targetID string) (*CdpTab, error) {
	result, err := b.Session().Call("Target.attachToTarget", map[string]any{
		"targetId": targetID,
		"flatten":  true,
	})
	if err != nil {
		return nil, fmt.Errorf("attach to target: %w", err)
	}

	var attached struct {
		SessionID string `json:"sessionId"`
	}
	if err := json.Unmarshal(result, &attached); err != nil {
		return nil, err
	}

	t := &CdpTab{
		targetID:  targetID,
		sessionID: attached.SessionID,
		session:   b.Session(),
	}

	// Enable Runtime domain so JS evaluation works immediately.
	if _, err := t.Call("Runtime.enable", nil); err != nil {
		return nil, fmt.Errorf("enable runtime domain: %w", err)
	}

	return t, nil
}

// NewFromAttached wraps an already-attached child session (delivered via
// Target.attachedToTarget from auto-attach) into a CdpTab without issuing a
// second Target.attachToTarget.
//
// It deliberately does NOT enable the Runtime domain: when the target was
// frozen with waitForDebuggerOnStart, Runtime.enable does not return until the
// target is resumed via RunIfWaitingForDebugger, so enabling it here would
// deadlock (Runtime.enable waits for resume, but resume happens later). Enable
// the Network domain first, resume, then call EnableRuntime. For non-frozen
// targets you may call EnableRuntime immediately.
func NewFromAttached(b *browser.CdpBrowser, targetID, sessionID string) (*CdpTab, error) {
	return &CdpTab{
		targetID:  targetID,
		sessionID: sessionID,
		session:   b.Session(),
	}, nil
}

// EnableRuntime enables the Runtime domain so JS evaluation works. For a target
// frozen by waitForDebuggerOnStart, call this only AFTER RunIfWaitingForDebugger,
// otherwise it will block until the call timeout.
func EnableRuntime(t *CdpTab) error {
	if _, err := t.Call("Runtime.enable", nil); err != nil {
		return fmt.Errorf("enable runtime domain: %w", err)
	}
	return nil
}

// SetAutoAttach toggles browser-level auto-attach. When enable is true, any new
// target (including popups the page itself opens via window.open / target=_blank,
// even with noopener) is attached automatically; with waitForDebuggerOnStart the
// new target is frozen before running any script, letting callers enable the
// Network domain before the first request is issued. Pass enable=false to stop
// auto-attaching (already-attached sessions stay valid).
//
// Scope auto-attach narrowly (around the click that opens the popup): while it is
// on, targets you create yourself (e.g. tab.Open) are also frozen.
func SetAutoAttach(b *browser.CdpBrowser, enable, waitForDebuggerOnStart bool) error {
	_, err := b.Session().Call("Target.setAutoAttach", map[string]any{
		"autoAttach":             enable,
		"waitForDebuggerOnStart": enable && waitForDebuggerOnStart,
		"flatten":                true,
	})
	return err
}

// SetDiscoverTargets toggles Target.setDiscoverTargets. When discover=true,
// Target.getTargets (see GetTargets) includes OOPIF iframe targets that HTTP
// /json/list never returns. Required before Attach to hs.qlydata.com frames.
func SetDiscoverTargets(b *browser.CdpBrowser, discover bool) error {
	_, err := b.Session().Call("Target.setDiscoverTargets", map[string]any{
		"discover": discover,
	})
	if err != nil {
		return fmt.Errorf("Target.setDiscoverTargets: %w", err)
	}
	return nil
}

// GetTargets lists targets via CDP Target.getTargets (includes page + iframe when
// discovery is on). Prefer this over List when attaching to cross-origin iframes.
func GetTargets(b *browser.CdpBrowser) ([]TargetInfo, error) {
	result, err := b.Session().Call("Target.getTargets", nil)
	if err != nil {
		return nil, fmt.Errorf("Target.getTargets: %w", err)
	}
	var out struct {
		TargetInfos []struct {
			TargetID string `json:"targetId"`
			Type     string `json:"type"`
			Title    string `json:"title"`
			URL      string `json:"url"`
		} `json:"targetInfos"`
	}
	if err := json.Unmarshal(result, &out); err != nil {
		return nil, err
	}
	targets := make([]TargetInfo, 0, len(out.TargetInfos))
	for _, ti := range out.TargetInfos {
		targets = append(targets, TargetInfo{
			TargetID: ti.TargetID,
			Type:     ti.Type,
			Title:    ti.Title,
			URL:      ti.URL,
		})
	}
	return targets, nil
}

// RunIfWaitingForDebugger resumes a target that was frozen by
// waitForDebuggerOnStart. Call it after network listeners are in place.
func RunIfWaitingForDebugger(t *CdpTab) error {
	_, err := t.Call("Runtime.runIfWaitingForDebugger", nil)
	return err
}

// OnAttachedToTarget subscribes to Target.attachedToTarget events and returns a
// cancel function. Requires SetAutoAttach to have been enabled.
func OnAttachedToTarget(b *browser.CdpBrowser, handler func(AttachedTarget)) func() {
	return b.Session().On("Target.attachedToTarget", func(params json.RawMessage) {
		var ev struct {
			SessionID  string `json:"sessionId"`
			TargetInfo struct {
				TargetID string `json:"targetId"`
				Type     string `json:"type"`
				URL      string `json:"url"`
			} `json:"targetInfo"`
			WaitingForDebugger bool `json:"waitingForDebugger"`
		}
		if err := json.Unmarshal(params, &ev); err != nil {
			return
		}
		handler(AttachedTarget{
			SessionID:          ev.SessionID,
			TargetID:           ev.TargetInfo.TargetID,
			Type:               ev.TargetInfo.Type,
			URL:                ev.TargetInfo.URL,
			WaitingForDebugger: ev.WaitingForDebugger,
		})
	})
}

// MainFrameIdentity is one Page.getFrameTree snapshot of the top-level frame.
// URL is intentionally raw here; callers decide whether to hash or redact it.
type MainFrameIdentity struct {
	TargetID string
	FrameID  string
	LoaderID string
	URL      string
}

// MainFrameIdentityContext samples target/main-frame/loader/url in one CDP
// response so a caller cannot accidentally bind a permit to mixed generations.
func MainFrameIdentityContext(ctx context.Context, t *CdpTab) (MainFrameIdentity, error) {
	if t == nil {
		return MainFrameIdentity{}, fmt.Errorf("nil tab")
	}
	raw, err := t.CallContext(ctx, "Page.getFrameTree", nil)
	if err != nil {
		return MainFrameIdentity{}, err
	}
	var tree struct {
		FrameTree struct {
			Frame struct {
				ID       string `json:"id"`
				LoaderID string `json:"loaderId"`
				URL      string `json:"url"`
			} `json:"frame"`
		} `json:"frameTree"`
	}
	if err := json.Unmarshal(raw, &tree); err != nil {
		return MainFrameIdentity{}, fmt.Errorf("decode Page.getFrameTree: %w", err)
	}
	frame := tree.FrameTree.Frame
	if frame.ID == "" {
		return MainFrameIdentity{}, fmt.Errorf("Page.getFrameTree missing main frame id")
	}
	return MainFrameIdentity{TargetID: t.TargetID(), FrameID: frame.ID, LoaderID: frame.LoaderID, URL: frame.URL}, nil
}

// NavigateResult preserves the Page.navigate response needed to prove a
// cross-document main-frame commit.
type NavigateResult struct {
	FrameID  string
	LoaderID string
}

// NavigateCertainty describes what the caller can honestly prove about the
// command boundary.
type NavigateCertainty string

const (
	NavigateNotInvoked    NavigateCertainty = "not_invoked"
	NavigateObserved      NavigateCertainty = "observed"
	NavigateIndeterminate NavigateCertainty = "indeterminate"
)

// NavigateError classifies a failed Page.navigate without pretending that a
// WebSocket timeout/close proves the command was never received.
type NavigateError struct {
	Certainty NavigateCertainty
	Err       error
}

func (e *NavigateError) Error() string { return e.Err.Error() }
func (e *NavigateError) Unwrap() error { return e.Err }

// NavigateWithResultContext navigates and returns the response loader/frame.
func NavigateWithResultContext(ctx context.Context, t *CdpTab, url string) (NavigateResult, error) {
	if t == nil {
		return NavigateResult{}, &NavigateError{Certainty: NavigateNotInvoked, Err: fmt.Errorf("nil tab")}
	}
	if url == "" {
		return NavigateResult{}, &NavigateError{Certainty: NavigateNotInvoked, Err: fmt.Errorf("empty navigate URL")}
	}
	result, err := t.CallContext(ctx, "Page.navigate", map[string]any{
		"url": url,
	})
	if err != nil {
		certainty := NavigateIndeterminate
		var cdpErr *protocol.CDPError
		if errors.As(err, &cdpErr) {
			certainty = NavigateObserved
		}
		return NavigateResult{}, &NavigateError{Certainty: certainty, Err: err}
	}
	var nav struct {
		FrameID   string `json:"frameId"`
		LoaderID  string `json:"loaderId"`
		ErrorText string `json:"errorText"`
	}
	if err := json.Unmarshal(result, &nav); err != nil {
		return NavigateResult{}, &NavigateError{Certainty: NavigateObserved, Err: fmt.Errorf("decode Page.navigate response: %w", err)}
	}
	if nav.ErrorText != "" {
		return NavigateResult{FrameID: nav.FrameID, LoaderID: nav.LoaderID}, &NavigateError{Certainty: NavigateObserved, Err: fmt.Errorf("navigate to %s: %s", url, nav.ErrorText)}
	}
	return NavigateResult{FrameID: nav.FrameID, LoaderID: nav.LoaderID}, nil
}

// Navigate navigates the tab to the given URL.
func Navigate(t *CdpTab, url string) error {
	_, err := NavigateWithResultContext(context.Background(), t, url)
	return err
}

// WaitLoad waits for the page load event to fire.
// It registers listeners before checking state to avoid race conditions.
// It detects in-flight navigations via Page.frameStartedLoading to avoid
// returning prematurely when readyState is still "complete" from the previous page.
func WaitLoad(t *CdpTab, opts ...Option) error {
	return WaitLoadContext(context.Background(), t, opts...)
}

// WaitLoadContext is WaitLoad bounded by both its local timeout and ctx.
func WaitLoadContext(ctx context.Context, t *CdpTab, opts ...Option) error {
	if ctx == nil {
		ctx = context.Background()
	}
	o := defaultTabOptions()
	for _, fn := range opts {
		fn(o)
	}

	// Enable Page domain first.
	if _, err := t.CallContext(ctx, "Page.enable", nil); err != nil {
		return fmt.Errorf("enable page domain: %w", err)
	}

	tabSessionID := t.SessionID()

	// Register listeners BEFORE checking readyState to avoid race.
	loadCh := make(chan struct{}, 1)
	offLoad := t.session.OnForSession(tabSessionID, "Page.loadEventFired", func(params json.RawMessage) {
		select {
		case loadCh <- struct{}{}:
		default:
		}
	})
	defer offLoad()

	navCh := make(chan struct{}, 1)
	offNav := t.session.OnForSession(tabSessionID, "Page.frameStartedLoading", func(params json.RawMessage) {
		select {
		case navCh <- struct{}{}:
		default:
		}
	})
	defer offNav()

	// Check if the page is already loaded.
	result, err := t.CallContext(ctx, "Runtime.evaluate", map[string]any{
		"expression":    "document.readyState",
		"returnByValue": true,
	})
	if err == nil {
		var evalResult struct {
			Result struct {
				Value string `json:"value"`
			} `json:"result"`
		}
		if json.Unmarshal(result, &evalResult) == nil && evalResult.Result.Value == "complete" {
			// Verify no navigation is in progress.
			select {
			case <-navCh:
				// A navigation just started — fall through to wait for load.
			default:
				return nil
			}
		}
	}

	timer := time.NewTimer(o.waitLoadTimeout)
	defer timer.Stop()

	select {
	case <-loadCh:
		return nil
	case <-timer.C:
		return protocol.ErrTimeout
	case <-ctx.Done():
		return ctx.Err()
	case <-t.session.Done():
		return conn.ErrClosed
	}
}

// WaitNavigation waits for a page navigation to complete.
// Call this BEFORE triggering the action that causes navigation (e.g., pressing Enter),
// so the event listener is registered first. Then trigger the action, and the function
// will wait for the load event.
//
// Usage:
//
//	done := tab.WaitNavigation(t)
//	input.Press(t, "Enter")  // triggers navigation
//	err := done()             // blocks until navigation completes
func WaitNavigation(t *CdpTab, opts ...Option) func() error {
	o := defaultTabOptions()
	for _, fn := range opts {
		fn(o)
	}

	// Enable Page domain.
	if _, err := t.Call("Page.enable", nil); err != nil {
		return func() error { return fmt.Errorf("enable page domain: %w", err) }
	}

	ch := make(chan struct{}, 1)
	off := t.session.OnForSession(t.SessionID(), "Page.loadEventFired", func(params json.RawMessage) {
		select {
		case ch <- struct{}{}:
		default:
		}
	})

	return func() error {
		defer off()

		timer := time.NewTimer(o.waitLoadTimeout)
		defer timer.Stop()

		select {
		case <-ch:
			return nil
		case <-timer.C:
			return protocol.ErrTimeout
		case <-t.session.Done():
			return conn.ErrClosed
		}
	}
}
