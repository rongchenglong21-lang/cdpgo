package baidu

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

type baiduSearcher struct {
	base cdp_search.BaseSearcher
	opts cdp_search.SearchOptions
}

func New(b *browser.CdpBrowser, opts ...cdp_search.SearchOption) (cdp_search.Searcher, error) {
	o := cdp_search.ApplyOptions(opts)

	t, err := tab.Open(b, "about:blank")
	if err != nil {
		return nil, fmt.Errorf("baidu: open tab: %w", err)
	}

	return &baiduSearcher{
		base: cdp_search.NewBaseSearcher(b, t, o.Logger),
		opts: o,
	}, nil
}

func (s *baiduSearcher) Search(query string, opts ...cdp_search.SearchOption) ([]cdp_search.SearchResult, error) {
	o := s.opts
	for _, fn := range opts {
		fn(&o)
	}
	return s.base.DoSearch(query, o, buildURL, match.Prefix("/s"), parseHTML, parseDOM)
}

func (s *baiduSearcher) Close() error {
	return tab.Close(s.base.Browser(), s.base.Tab().TargetID())
}

func buildURL(query string, pageIdx int) string {
	u := fmt.Sprintf("https://www.baidu.com/s?wd=%s", url.QueryEscape(query))
	if pageIdx > 0 {
		u += fmt.Sprintf("&pn=%d", pageIdx*10)
	}
	return u
}

func parseHTML(body []byte) ([]cdp_search.SearchResult, error) {
	results := cdp_search.ExtractByPattern(body, HTMLResultPattern)
	if len(results) == 0 {
		return nil, fmt.Errorf("baidu: no results from HTML regex")
	}
	return results, nil
}

func parseDOM(t *tab.CdpTab) ([]cdp_search.SearchResult, error) {
	raw, err := js.Eval(t, `(function() {
		var items = document.querySelectorAll('#content_left .c-container');
		var results = [];
		for (var i = 0; i < items.length; i++) {
			var div = items[i];
			// Skip ads
			if (div.hasAttribute('data-tuiguang')) continue;
			if (div.querySelector('.c-label-text')) continue;
			var a = div.querySelector('h3 a');
			if (!a) continue;
			// Try to get real URL: mu attr > data-landurl > c-showurl text > a.href (redirect)
			var url = div.getAttribute('mu') || a.getAttribute('data-landurl') || '';
			if (!url) {
				var showurl = div.querySelector('span.c-showurl, a.c-showurl');
				if (showurl) {
					var su = showurl.textContent.trim();
					if (su && su.indexOf('http') !== 0) su = 'http://' + su;
					url = su;
				}
			}
			if (!url) url = a.href;
			var snippet = '';
			var abs = div.querySelector('.c-abstract, [class*="content-right"]');
			if (abs) snippet = abs.innerText;
			results.push({title: a.innerText, url: url, snippet: snippet});
		}
		return results;
	})()`)
	if err != nil {
		return nil, fmt.Errorf("baidu: DOM eval: %w", err)
	}
	if string(raw) == "null" {
		return nil, fmt.Errorf("baidu: DOM eval returned null (page may not contain results)")
	}
	var results []cdp_search.SearchResult
	if err := json.Unmarshal(raw, &results); err != nil {
		return nil, fmt.Errorf("baidu: DOM unmarshal: %w", err)
	}
	return results, nil
}
