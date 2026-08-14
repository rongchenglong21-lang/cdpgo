package assistant

import (
	"fmt"
	"strings"

	htmltomd "github.com/JohannesKaufmann/html-to-markdown/v2"
	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/js"
	"github.com/rongchenglong21-lang/cdpgo/page"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// FetchMarkdown loads the given URL and returns the page content as Markdown.
func FetchMarkdown(b *browser.CdpBrowser, targetURL string, opts ...FetchOption) (string, error) {
	if b == nil {
		return "", fmt.Errorf("fetch markdown: nil browser")
	}
	if strings.TrimSpace(targetURL) == "" {
		return "", fmt.Errorf("fetch markdown: empty target URL")
	}
	o := defaultFetchOptions()
	for _, fn := range opts {
		fn(&o)
	}
	if o.Timeout <= 0 {
		return "", fmt.Errorf("fetch markdown: timeout must be positive")
	}

	// Open blank tab, then navigate — ensures WaitLoad waits for the actual page.
	t, err := tab.Open(b, "about:blank")
	if err != nil {
		return "", fmt.Errorf("fetch markdown: open tab: %w", err)
	}
	defer tab.Close(b, t.TargetID())

	if err := tab.Navigate(t, targetURL); err != nil {
		return "", fmt.Errorf("fetch markdown: navigate: %w", err)
	}
	if err := tab.WaitLoad(t, tab.WithWaitLoadTimeout(o.Timeout)); err != nil {
		return "", fmt.Errorf("fetch markdown: wait load: %w", err)
	}

	if o.WaitReady != "" {
		if _, err := page.WaitFor(t, o.WaitReady, page.WithWaitTimeout(o.Timeout)); err != nil {
			return "", fmt.Errorf("fetch markdown: wait ready %q: %w", o.WaitReady, err)
		}
	}

	// Get body innerHTML (html-to-markdown works best with body content, not full document).
	bodyHTML, err := js.EvalAs[string](t, "document.body.innerHTML")
	if err != nil {
		return "", fmt.Errorf("fetch markdown: get body html: %w", err)
	}

	md, err := htmltomd.ConvertString(bodyHTML)
	if err != nil {
		return "", fmt.Errorf("fetch markdown: convert: %w", err)
	}
	return md, nil
}

// FetchMarkdownQuick is a convenience function: connect to browser → fetch → done.
func FetchMarkdownQuick(debugURL, targetURL string, opts ...FetchOption) (string, error) {
	b, err := browser.Attach(debugURL)
	if err != nil {
		return "", fmt.Errorf("fetch markdown quick: attach: %w", err)
	}
	defer b.Close()
	return FetchMarkdown(b, targetURL, opts...)
}
