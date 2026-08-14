package assistant

import "strings"

// MatchDomain checks if host matches pattern.
// Supports: "api.baidu.com" (exact), "*.baidu.com" (wildcard), ".baidu.com" (suffix).
func MatchDomain(host, pattern string) bool {
	host = strings.ToLower(strings.TrimSpace(host))
	pattern = strings.ToLower(strings.TrimSpace(pattern))

	if host == "" || pattern == "" {
		return false
	}

	// Strip leading dot from host (cookies often have ".example.com").
	host = strings.TrimPrefix(host, ".")

	// Exact match.
	if host == pattern {
		return true
	}

	// Suffix match: ".baidu.com" matches "api.baidu.com" and "baidu.com".
	if strings.HasPrefix(pattern, ".") {
		suffix := pattern // ".baidu.com"
		return host == pattern[1:] || strings.HasSuffix(host, suffix)
	}

	// Wildcard match: "*.baidu.com" matches "api.baidu.com" and "baidu.com".
	if strings.HasPrefix(pattern, "*.") {
		suffix := pattern[1:] // ".baidu.com"
		base := pattern[2:]   // "baidu.com"
		return host == base || strings.HasSuffix(host, suffix)
	}

	return false
}
