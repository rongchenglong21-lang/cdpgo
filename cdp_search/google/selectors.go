package google

import "regexp"

// HTML regex for network intercept parsing.
// Matches <a href="/url?q=REAL_URL"> followed by <h3> title (allowing HTML tags like <em> inside).
var HTMLResultPattern = regexp.MustCompile(
	`(?s)<a[^>]+href="/url\?q=(?P<url>https?://[^&"]+)[^"]*"[^>]*>.*?<h3[^>]*>(?P<title>.*?)</h3>`,
)
