package cdp_search

import (
	"fmt"
	"strings"
	"time"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/network"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// BaseSearcher provides the shared search loop for all engines.
type BaseSearcher struct {
	browser *browser.CdpBrowser
	tab     *tab.CdpTab
	logger  Logger
}

// NewBaseSearcher creates a BaseSearcher.
func NewBaseSearcher(b *browser.CdpBrowser, t *tab.CdpTab, l Logger) BaseSearcher {
	return BaseSearcher{browser: b, tab: t, logger: l}
}

// Browser returns the browser instance (for Close in engine implementations).
func (b *BaseSearcher) Browser() *browser.CdpBrowser { return b.browser }

// Tab returns the tab instance.
func (b *BaseSearcher) Tab() *tab.CdpTab { return b.tab }

// SearchOnePage performs a single-page search: network intercept first, DOM fallback.
func (b *BaseSearcher) SearchOnePage(
	searchURL string,
	networkMatcher match.Matcher,
	parseHTML func(body []byte) ([]SearchResult, error),
	parseDOM func(t *tab.CdpTab) ([]SearchResult, error),
	timeout time.Duration,
) ([]SearchResult, error) {
	// Start network listener before navigation.
	listener, err := network.Listen(b.tab, networkMatcher)
	if err != nil {
		b.logger.Warn("network listener failed, using DOM only", "err", err)
		return b.domFallback(searchURL, parseDOM, timeout)
	}

	if err := tab.Navigate(b.tab, searchURL); err != nil {
		listener.Stop()
		return nil, fmt.Errorf("%w: %w", ErrPageLoad, err)
	}

	// Try network intercept: loop channel, filter for HTML responses.
	results := b.tryNetworkIntercept(listener, parseHTML, timeout/2)
	listener.Stop() // Stop immediately — no longer needed.

	if len(results) > 0 {
		b.logger.Info("network intercept succeeded", "count", len(results))
		return results, nil
	}

	// Fallback: DOM parsing.
	b.logger.Debug("network intercept no results, falling back to DOM")
	if err := tab.WaitLoad(b.tab, tab.WithWaitLoadTimeout(timeout)); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPageLoad, err)
	}
	domResults, err := parseDOM(b.tab)
	if err != nil {
		return nil, err
	}
	b.logger.Info("DOM parse succeeded", "count", len(domResults))
	return domResults, nil
}

// tryNetworkIntercept reads from the listener channel, filtering for text/html 200 responses.
// Returns results on first successful parse, or nil on timeout.
func (b *BaseSearcher) tryNetworkIntercept(
	listener *network.CdpListener,
	parseHTML func(body []byte) ([]SearchResult, error),
	timeout time.Duration,
) []SearchResult {
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case intercepted, ok := <-listener.C():
			if !ok {
				return nil
			}
			// Filter: must be HTTP 200, text/html, with body.
			if intercepted.Response.Status != 200 {
				continue
			}
			if !strings.Contains(intercepted.Response.MIMEType, "text/html") {
				continue
			}
			if len(intercepted.Response.Body) == 0 {
				continue
			}
			results, err := parseHTML(intercepted.Response.Body)
			if err != nil {
				b.logger.Warn("network HTML parse failed", "err", err, "size", len(intercepted.Response.Body))
				continue
			}
			if len(results) > 0 {
				return results
			}
		case <-timer.C:
			return nil
		}
	}
}

func (b *BaseSearcher) domFallback(
	searchURL string,
	parseDOM func(t *tab.CdpTab) ([]SearchResult, error),
	timeout time.Duration,
) ([]SearchResult, error) {
	if err := tab.Navigate(b.tab, searchURL); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPageLoad, err)
	}
	if err := tab.WaitLoad(b.tab, tab.WithWaitLoadTimeout(timeout)); err != nil {
		return nil, fmt.Errorf("%w: %w", ErrPageLoad, err)
	}
	return parseDOM(b.tab)
}

// DoSearch runs the multi-page search loop with delays and dedup.
func (b *BaseSearcher) DoSearch(
	query string,
	opts SearchOptions,
	buildURL func(query string, pageIdx int) string,
	networkMatcher match.Matcher,
	parseHTML func(body []byte) ([]SearchResult, error),
	parseDOM func(t *tab.CdpTab) ([]SearchResult, error),
) ([]SearchResult, error) {
	if err := opts.Validate(); err != nil {
		return nil, fmt.Errorf("invalid search options: %w", err)
	}
	// Validate query.
	if strings.TrimSpace(query) == "" {
		return nil, fmt.Errorf("%w: empty query", ErrNoResults)
	}

	var allResults []SearchResult
	seen := make(map[string]bool)

loop:
	for pg := 0; pg < opts.MaxPages; pg++ {
		// Check cancellation.
		if opts.Done != nil {
			select {
			case <-opts.Done:
				b.logger.Info("search cancelled")
				break loop
			default:
			}
		}

		if pg > 0 {
			RandomDelay(opts.PageDelayMin, opts.PageDelayMax, opts.Done)
			b.logger.Debug("page delay done", "page", pg+1)
		}

		searchURL := buildURL(query, pg)
		b.logger.Info("searching page", "page", pg+1, "url", searchURL)

		results, err := b.SearchOnePage(searchURL, networkMatcher, parseHTML, parseDOM, opts.Timeout)
		if err != nil {
			b.logger.Error("page search failed", "page", pg+1, "err", err)
			break
		}

		for _, r := range results {
			if !seen[r.URL] {
				seen[r.URL] = true
				allResults = append(allResults, r)
			}
		}

		if len(allResults) >= opts.MaxResults {
			allResults = allResults[:opts.MaxResults]
			break
		}

		if len(results) == 0 {
			b.logger.Info("no more results, stopping", "page", pg+1)
			break
		}
	}

	// Post-search delay.
	RandomDelay(opts.DelayMin, opts.DelayMax, opts.Done)

	if len(allResults) == 0 {
		return nil, ErrNoResults
	}
	b.logger.Info("search complete", "total", len(allResults))
	return allResults, nil
}
