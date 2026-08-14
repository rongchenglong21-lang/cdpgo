package browser

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"

	"github.com/rongchenglong21-lang/cdpgo/conn"
	"github.com/rongchenglong21-lang/cdpgo/protocol"
)

// CdpBrowser represents a Chrome browser instance.
type CdpBrowser struct {
	debugURL string
	session  *protocol.CdpSession
}

// Attach connects to a running Chrome instance at the given debug URL (e.g., "http://localhost:9222").
func Attach(debugURL string, opts ...Option) (*CdpBrowser, error) {
	o := defaultOptions()
	for _, fn := range opts {
		fn(o)
	}

	debugURL = strings.TrimRight(debugURL, "/")
	parsed, err := url.Parse(debugURL)
	if err != nil || parsed.Host == "" || (parsed.Scheme != "http" && parsed.Scheme != "https") {
		return nil, fmt.Errorf("attach: invalid debug URL %q", debugURL)
	}
	if o.httpTimeout <= 0 {
		return nil, fmt.Errorf("attach: HTTP timeout must be positive")
	}

	wsURL, err := getWebSocketURL(debugURL, o)
	if err != nil {
		return nil, fmt.Errorf("get websocket url: %w", err)
	}

	c, err := conn.Dial(wsURL, o.connOpts...)
	if err != nil {
		return nil, fmt.Errorf("dial websocket: %w", err)
	}

	session := protocol.NewCdpSession(c, o.sessionOpts...)
	session.Start()

	return &CdpBrowser{
		debugURL: debugURL,
		session:  session,
	}, nil
}

// Close disconnects from the browser.
func (b *CdpBrowser) Close() error {
	return b.session.Close()
}

// Done returns a channel closed when the CDP session ends.
func (b *CdpBrowser) Done() <-chan struct{} {
	return b.session.Done()
}

// Session returns the underlying protocol session for advanced usage.
func (b *CdpBrowser) Session() *protocol.CdpSession {
	return b.session
}

// DebugURL returns the browser's debug URL.
func (b *CdpBrowser) DebugURL() string {
	return b.debugURL
}

type versionInfo struct {
	WebSocketDebuggerURL string `json:"webSocketDebuggerUrl"`
}

func getWebSocketURL(debugURL string, o *options) (string, error) {
	client := &http.Client{Timeout: o.httpTimeout}
	resp, err := client.Get(debugURL + "/json/version")
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("debug endpoint returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	var info versionInfo
	if err := json.Unmarshal(body, &info); err != nil {
		return "", err
	}

	if info.WebSocketDebuggerURL == "" {
		return "", fmt.Errorf("webSocketDebuggerUrl not found in /json/version response")
	}

	return info.WebSocketDebuggerURL, nil
}
