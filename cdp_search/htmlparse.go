package cdp_search

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

var htmlTagRe = regexp.MustCompile(`<[^>]*>`)

// StripHTMLTags removes all HTML tags and decodes HTML entities.
func StripHTMLTags(s string) string {
	s = htmlTagRe.ReplaceAllString(s, "")
	s = html.UnescapeString(s)
	s = strings.TrimSpace(s)
	return s
}

// ExtractByPattern extracts SearchResults from HTML using a regex with named groups.
// The pattern must define "url" and "title" named groups; "snippet" is optional.
func ExtractByPattern(html []byte, pattern *regexp.Regexp) []SearchResult {
	matches := pattern.FindAllSubmatch(html, -1)
	if len(matches) == 0 {
		return nil
	}

	names := pattern.SubexpNames()
	urlIdx, titleIdx, snippetIdx := -1, -1, -1
	for i, name := range names {
		switch name {
		case "url":
			urlIdx = i
		case "title":
			titleIdx = i
		case "snippet":
			snippetIdx = i
		}
	}
	if urlIdx < 0 || titleIdx < 0 {
		return nil
	}

	var results []SearchResult
	for _, m := range matches {
		rawURL := StripHTMLTags(string(m[urlIdx]))
		// Validate URL: must be http(s).
		if !isValidURL(rawURL) {
			continue
		}
		r := SearchResult{
			URL:   rawURL,
			Title: StripHTMLTags(string(m[titleIdx])),
		}
		if snippetIdx >= 0 && snippetIdx < len(m) {
			r.Snippet = StripHTMLTags(string(m[snippetIdx]))
		}
		if r.Title != "" {
			results = append(results, r)
		}
	}
	return results
}

func isValidURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil {
		return false
	}
	return u.Scheme == "http" || u.Scheme == "https"
}
