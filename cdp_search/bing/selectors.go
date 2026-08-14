package bing

import "regexp"

var HTMLResultPattern = regexp.MustCompile(
	`(?s)<li[^>]+class="b_algo"[^>]*>.*?<h2><a[^>]+href="(?P<url>[^"]+)"[^>]*>(?P<title>.*?)</a></h2>.*?(?:<p[^>]*>(?P<snippet>.*?)</p>)?.*?</li>`,
)
