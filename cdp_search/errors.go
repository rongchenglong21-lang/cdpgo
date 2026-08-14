package cdp_search

import "errors"

var (
	ErrNoResults     = errors.New("no search results found")
	ErrPageLoad      = errors.New("page load failed")
	ErrSearchTimeout = errors.New("search operation timed out")
	ErrNextPage      = errors.New("next page navigation failed")
)
