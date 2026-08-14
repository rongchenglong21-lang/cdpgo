package google

import (
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	cdp_search "github.com/rongchenglong21-lang/cdpgo/cdp_search"
	"github.com/rongchenglong21-lang/cdpgo/js"
	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

type googleSearcher struct {
	base cdp_search.BaseSearcher
	opts cdp_search.SearchOptions
}

// New creates a Google searcher using an existing browser connection.
func New(b *browser.CdpBrowser, opts ...cdp_search.SearchOption) (cdp_search.Searcher, error) {
	o := cdp_search.ApplyOptions(opts)

	t, err := tab.Open(b, "about:blank")
	if err != nil {
		return nil, fmt.Errorf("google: open tab: %w", err)
	}

	return &googleSearcher{
		base: cdp_search.NewBaseSearcher(b, t, o.Logger),
		opts: o,
	}, nil
}

func (g *googleSearcher) Search(query string, opts ...cdp_search.SearchOption) ([]cdp_search.SearchResult, error) {
	o := g.opts
	for _, fn := range opts {
		fn(&o)
	}

	return g.base.DoSearch(query, o, buildURL, match.Prefix("/search"), parseHTML, parseDOM)
}

func (g *googleSearcher) Close() error {
	return tab.Close(g.base.Browser(), g.base.Tab().TargetID())
}

func buildURL(query string, pageIdx int) string {
	u := fmt.Sprintf("https://www.google.com/search?q=%s", url.QueryEscape(query))
	if pageIdx > 0 {
		u += fmt.Sprintf("&start=%d", pageIdx*10)
	}
	return u
}

func parseHTML(body []byte) ([]cdp_search.SearchResult, error) {
	results := cdp_search.ExtractByPattern(body, HTMLResultPattern)
	if len(results) == 0 {
		return nil, fmt.Errorf("google: no results from HTML regex")
	}
	return results, nil
}

func parseDOM(t *tab.CdpTab) ([]cdp_search.SearchResult, error) {
	raw, err := js.Eval(t, `(function() {
		var items = document.querySelectorAll('#rso h3');
		var results = [];
		for (var i = 0; i < items.length; i++) {
			var h3 = items[i];
			if (h3.closest('#tads') || h3.closest('#bottomads')) continue;
			var a = h3.closest('a');
			var url = a ? a.href : '';
			var snippet = '';
			var parent = h3.closest('.g');
			if (parent) {
				var span = parent.querySelector('.VwiC3b, [data-sncf]');
				if (span) snippet = span.innerText;
			}
			if (url) results.push({title: h3.innerText, url: url, snippet: snippet});
		}
		return results;
	})()`)
	if err != nil {
		return nil, fmt.Errorf("google: DOM eval: %w", err)
	}
	if string(raw) == "null" {
		return nil, fmt.Errorf("google: DOM eval returned null (page may not contain results)")
	}
	var results []cdp_search.SearchResult
	if err := json.Unmarshal(raw, &results); err != nil {
		return nil, fmt.Errorf("google: DOM unmarshal: %w", err)
	}
	return results, nil
}
