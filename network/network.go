package network

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"net/url"
	"sync"

	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// CdpListener listens for network events matching a given pattern.
type CdpListener struct {
	tab         *tab.CdpTab
	matcher     match.Matcher
	ch          chan Intercepted
	stopOnce    sync.Once
	done        chan struct{}
	wg          sync.WaitGroup
	mu          sync.Mutex // protects stopped + wg.Add coordination
	stopped     bool
	err         error
	cancels     []func()
	requests    sync.Map // requestID -> RequestInfo
	pendingResp sync.Map // requestID -> pendingResponse
}

// pendingResponse holds response metadata waiting for loadingFinished.
type pendingResponse struct {
	reqInfo  RequestInfo
	url      string
	status   int
	headers  map[string]string
	mimeType string
}

// Listen starts monitoring network requests matching the given matcher.
func Listen(t *tab.CdpTab, m match.Matcher, opts ...Option) (*CdpListener, error) {
	o := defaultOpts()
	for _, fn := range opts {
		fn(o)
	}
	if err := validateListenArgs(t, m, o); err != nil {
		return nil, err
	}

	// Enable Network domain.
	if _, err := t.Call("Network.enable", nil); err != nil {
		return nil, err
	}

	return register(t, m, o), nil
}

// ListenFrozen starts monitoring on a target frozen by waitForDebuggerOnStart.
// Unlike Listen it does not wait for the Network.enable response: when the
// frozen target shares a renderer with an opener blocked in window.open, the
// ack only arrives after the target is resumed, so a blocking call would time
// out. Handlers are registered first, then Network.enable is sent async; send
// Runtime.runIfWaitingForDebugger afterwards from the same goroutine — the
// shared connection preserves ordering, so enable is processed before the page
// runs and no request is missed.
func ListenFrozen(t *tab.CdpTab, m match.Matcher, opts ...Option) (*CdpListener, error) {
	o := defaultOpts()
	for _, fn := range opts {
		fn(o)
	}
	if err := validateListenArgs(t, m, o); err != nil {
		return nil, err
	}

	l := register(t, m, o)
	if err := t.CallAsync("Network.enable", nil); err != nil {
		l.Stop()
		return nil, err
	}
	return l, nil
}

func validateListenArgs(t *tab.CdpTab, m match.Matcher, o *options) error {
	if t == nil {
		return fmt.Errorf("network listen: nil tab")
	}
	if m == nil {
		return fmt.Errorf("network listen: nil matcher")
	}
	if o.bufferSize < 0 {
		return fmt.Errorf("network listen: buffer size must not be negative")
	}
	return nil
}

// register wires up the session-scoped event handlers and returns the listener.
func register(t *tab.CdpTab, m match.Matcher, o *options) *CdpListener {
	tabSessionID := t.SessionID()

	l := &CdpListener{
		tab:     t,
		matcher: m,
		ch:      make(chan Intercepted, o.bufferSize),
		done:    make(chan struct{}),
	}

	// Listen for requests (scoped to this tab's CDP session).
	offReq := t.Session().OnForSession(tabSessionID, "Network.requestWillBeSent", func(params json.RawMessage) {
		var ev struct {
			RequestID string `json:"requestId"`
			Request   struct {
				URL     string            `json:"url"`
				Method  string            `json:"method"`
				Headers map[string]string `json:"headers"`
				Body    string            `json:"postData"`
			} `json:"request"`
		}
		if err := json.Unmarshal(params, &ev); err != nil {
			return
		}

		reqPath := extractPath(ev.Request.URL)
		if !m.Match(reqPath) {
			return
		}

		l.requests.Store(ev.RequestID, RequestInfo{
			RequestID: ev.RequestID,
			URL:       ev.Request.URL,
			Method:    ev.Request.Method,
			Headers:   ev.Request.Headers,
			Body:      ev.Request.Body,
		})
	})

	// Listen for responses -- store metadata, wait for loadingFinished to fetch body.
	offResp := t.Session().OnForSession(tabSessionID, "Network.responseReceived", func(params json.RawMessage) {
		var ev struct {
			RequestID string `json:"requestId"`
			Response  struct {
				URL      string            `json:"url"`
				Status   int               `json:"status"`
				Headers  map[string]string `json:"headers"`
				MIMEType string            `json:"mimeType"`
			} `json:"response"`
		}
		if err := json.Unmarshal(params, &ev); err != nil {
			return
		}

		reqInfoVal, ok := l.requests.LoadAndDelete(ev.RequestID)
		if !ok {
			return
		}
		reqInfo := reqInfoVal.(RequestInfo)

		l.pendingResp.Store(ev.RequestID, pendingResponse{
			reqInfo:  reqInfo,
			url:      ev.Response.URL,
			status:   ev.Response.Status,
			headers:  ev.Response.Headers,
			mimeType: ev.Response.MIMEType,
		})
	})

	// Fetch body only after loading is finished.
	offFinished := t.Session().OnForSession(tabSessionID, "Network.loadingFinished", func(params json.RawMessage) {
		var ev struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(params, &ev); err != nil {
			return
		}

		val, ok := l.pendingResp.LoadAndDelete(ev.RequestID)
		if !ok {
			return
		}
		pr := val.(pendingResponse)

		// Atomically check stopped + wg.Add to prevent Add after Wait.
		l.mu.Lock()
		if l.stopped {
			l.mu.Unlock()
			return
		}
		l.wg.Add(1)
		l.mu.Unlock()
		go l.fetchBody(ev.RequestID, pr.reqInfo, pr.url, pr.status, pr.headers, pr.mimeType)
	})

	// Clean up on loading failure.
	offFailed := t.Session().OnForSession(tabSessionID, "Network.loadingFailed", func(params json.RawMessage) {
		var ev struct {
			RequestID string `json:"requestId"`
		}
		if err := json.Unmarshal(params, &ev); err != nil {
			return
		}
		l.pendingResp.Delete(ev.RequestID)
	})

	// A tab session can be detached while the browser-level WebSocket remains healthy.
	// Observe both detach and target destruction so readers fail immediately instead
	// of waiting for the API timeout.
	offDetached := t.Session().On("Target.detachedFromTarget", func(params json.RawMessage) {
		var ev struct {
			SessionID string `json:"sessionId"`
		}
		if json.Unmarshal(params, &ev) == nil && ev.SessionID == tabSessionID {
			l.mu.Lock()
			l.err = fmt.Errorf("-32001 Session not found: session %s detached", tabSessionID)
			l.mu.Unlock()
			go l.Stop()
		}
	})
	offDestroyed := t.Session().On("Target.targetDestroyed", func(params json.RawMessage) {
		var ev struct {
			TargetID string `json:"targetId"`
		}
		if json.Unmarshal(params, &ev) == nil && ev.TargetID == t.TargetID() {
			l.mu.Lock()
			l.err = fmt.Errorf("target closed: %s", ev.TargetID)
			l.mu.Unlock()
			go l.Stop()
		}
	})

	l.cancels = []func(){offReq, offResp, offFinished, offFailed, offDetached, offDestroyed}

	// Cascade shutdown: when the underlying CDP session dies, stop this listener
	// so readers of C() observe channel close instead of blocking forever.
	sessionDone := t.Session().Done()
	go func() {
		select {
		case <-sessionDone:
			l.mu.Lock()
			if l.err == nil {
				l.err = t.Session().Err()
			}
			l.mu.Unlock()
			l.Stop()
		case <-l.done:
		}
	}()

	return l
}

// C returns the channel for reading intercepted request-response pairs.
func (l *CdpListener) C() <-chan Intercepted {
	return l.ch
}

// Done closes when the listener is stopped or its CDP session disconnects.
func (l *CdpListener) Done() <-chan struct{} {
	return l.done
}

// Err returns the underlying session error when shutdown was caused by CDP.
func (l *CdpListener) Err() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.err
}

// Stop stops the listener and closes the channel.
func (l *CdpListener) Stop() {
	l.stopOnce.Do(func() {
		// Set stopped flag under mutex so no new wg.Add can happen after this.
		l.mu.Lock()
		l.stopped = true
		l.mu.Unlock()

		close(l.done)
		for _, cancel := range l.cancels {
			cancel()
		}
		l.wg.Wait()
		close(l.ch)
	})
}

func (l *CdpListener) fetchBody(requestID string, reqInfo RequestInfo, respURL string, status int, headers map[string]string, mimeType string) {
	defer l.wg.Done()

	select {
	case <-l.done:
		return
	default:
	}

	var body []byte
	result, err := l.tab.Call("Network.getResponseBody", map[string]any{
		"requestId": requestID,
	})
	if err == nil {
		var bodyResult struct {
			Body          string `json:"body"`
			Base64Encoded bool   `json:"base64Encoded"`
		}
		if json.Unmarshal(result, &bodyResult) == nil {
			if bodyResult.Base64Encoded {
				body, _ = base64.StdEncoding.DecodeString(bodyResult.Body)
			} else {
				body = []byte(bodyResult.Body)
			}
		}
	}

	intercepted := Intercepted{
		Request: reqInfo,
		Response: ResponseInfo{
			RequestID: requestID,
			URL:       respURL,
			Status:    status,
			Headers:   headers,
			Body:      body,
			MIMEType:  mimeType,
		},
	}

	select {
	case l.ch <- intercepted:
	case <-l.done:
	}
}

func extractPath(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	return u.Path
}
