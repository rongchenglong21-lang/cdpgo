package baidu

import (
	"fmt"

	"github.com/rongchenglong21-lang/cdpgo/browser"
	cdp_search "github.com/rongchenglong21-lang/cdpgo/cdp_search"
)

func Search(debugURL, query string, opts ...cdp_search.SearchOption) ([]cdp_search.SearchResult, error) {
	b, err := browser.Attach(debugURL)
	if err != nil {
		return nil, fmt.Errorf("baidu: attach: %w", err)
	}
	defer b.Close()

	s, err := New(b, opts...)
	if err != nil {
		return nil, err
	}
	defer s.Close()

	return s.Search(query)
}
