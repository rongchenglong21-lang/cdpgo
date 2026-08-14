package cdp_search

// SearchResult represents a single search result.
type SearchResult struct {
	Title   string
	URL     string
	Snippet string
}

// Searcher is the interface implemented by each search engine.
type Searcher interface {
	Search(query string, opts ...SearchOption) ([]SearchResult, error)
	Close() error
}
