package baidu

import "regexp"

// HTML regex: match c-container blocks with mu= (real URL) attribute and h3 title.
var HTMLResultPattern = regexp.MustCompile(
	`(?s)<div[^>]+class="[^"]*c-container[^"]*"[^>]+mu="(?P<url>[^"]+)"[^>]*>.*?<h3[^>]*>.*?<a[^>]*>(?P<title>.*?)</a>.*?</h3>`,
)
