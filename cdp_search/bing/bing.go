package bing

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

type bingSearcher struct {
	base cdp_search.BaseSearcher
	opts cdp_search.SearchOptions
}

func New(b *browser.CdpBrowser, opts ...cdp_search.SearchOption) (cdp_search.Searcher, error) {
	o := cdp_search.ApplyOptions(opts)

	t, err := tab.Open(b, "about:blank")
	if err != nil {
		return nil, fmt.Errorf("bing: open tab: %w", err)
	}

	return &bingSearcher{
		base: cdp_search.NewBaseSearcher(b, t, o.Logger),
		opts: o,
	}, nil
}

func (s *bingSearcher) Search(query string, opts ...cdp_search.SearchOption) ([]cdp_search.SearchResult, error) {
	o := s.opts
	for _, fn := range opts {
		fn(&o)
	}
	return s.base.DoSearch(query, o, buildURL, match.Prefix("/search"), parseHTML, parseDOM)
}

func (s *bingSearcher) Close() error {
	return tab.Close(s.base.Browser(), s.base.Tab().TargetID())
}

func buildURL(query string, pageIdx int) string {
	u := fmt.Sprintf("https://www.bing.com/search?q=%s", url.QueryEscape(query))
	if pageIdx > 0 {
		u += fmt.Sprintf("&first=%d", pageIdx*10+1)
	}
	return u
}

func parseHTML(body []byte) ([]cdp_search.SearchResult, error) {
	results := cdp_search.ExtractByPattern(body, HTMLResultPattern)
	if len(results) == 0 {
		return nil, fmt.Errorf("bing: no results from HTML regex")
	}
	return results, nil
}

func parseDOM(t *tab.CdpTab) ([]cdp_search.SearchResult, error) {
	raw, err := js.Eval(t, `(function() {
		var items = document.querySelectorAll('li.b_algo');
		var results = [];
		for (var i = 0; i < items.length; i++) {
			var li = items[i];
			var a = li.querySelector('h2 a');
			if (!a) continue;
			var snippet = '';
			var p = li.querySelector('.b_caption p, p.b_lineclamp2');
			if (p) snippet = p.innerText;
			results.push({title: a.innerText, url: a.href, snippet: snippet});
		}
		return results;
	})()`)
	if err != nil {
		return nil, fmt.Errorf("bing: DOM eval: %w", err)
	}
	if string(raw) == "null" {
		return nil, fmt.Errorf("bing: DOM eval returned null (page may not contain results)")
	}
	var results []cdp_search.SearchResult
	if err := json.Unmarshal(raw, &results); err != nil {
		return nil, fmt.Errorf("bing: DOM unmarshal: %w", err)
	}
	return results, nil
}
