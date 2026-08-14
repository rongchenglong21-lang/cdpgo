package match

import (
	"regexp"
	"strings"
)

// Matcher defines a URL path matching interface.
type Matcher interface {
	Match(path string) bool
}

// exactMatcher matches a path exactly.
type exactMatcher struct {
	pattern string
}

// Exact returns a matcher that requires an exact path match.
func Exact(pattern string) Matcher {
	return &exactMatcher{pattern: pattern}
}

func (m *exactMatcher) Match(path string) bool {
	return path == m.pattern
}

// prefixMatcher matches paths starting with a given prefix.
type prefixMatcher struct {
	prefix string
}

// Prefix returns a matcher that matches paths starting with the given prefix.
func Prefix(prefix string) Matcher {
	return &prefixMatcher{prefix: prefix}
}

func (m *prefixMatcher) Match(path string) bool {
	return strings.HasPrefix(path, m.prefix)
}

// wildcardMatcher matches paths using Spring-style wildcard patterns.
// ? matches a single character, * matches within a path segment, ** matches across segments.
type wildcardMatcher struct {
	pattern string
}

// Wildcard returns a matcher using Spring-style wildcard pattern matching.
//   - ? matches one character
//   - * matches any characters within a single path segment (not crossing /)
//   - ** matches zero or more path segments
func Wildcard(pattern string) Matcher {
	return &wildcardMatcher{pattern: pattern}
}

func (m *wildcardMatcher) Match(path string) bool {
	return matchWildcard(m.pattern, path)
}

func matchWildcard(pattern, path string) bool {
	// Split both into segments.
	patternSegs := splitSegments(pattern)
	pathSegs := splitSegments(path)
	return matchSegments(patternSegs, pathSegs)
}

func splitSegments(s string) []string {
	s = strings.Trim(s, "/")
	if s == "" {
		return nil
	}
	return strings.Split(s, "/")
}

func matchSegments(patternSegs, pathSegs []string) bool {
	steps := 0
	return doMatchSegments(patternSegs, 0, pathSegs, 0, &steps)
}

const maxMatchSteps = 10000

func doMatchSegments(patternSegs []string, pi int, pathSegs []string, si int, steps *int) bool {
	for pi < len(patternSegs) && si < len(pathSegs) {
		*steps++
		if *steps > maxMatchSteps {
			return false
		}
		seg := patternSegs[pi]
		if seg == "**" {
			// ** can match zero or more segments.
			// If this is the last pattern segment, match everything.
			if pi == len(patternSegs)-1 {
				return true
			}
			// Try matching ** with 0, 1, 2, ... path segments.
			for i := si; i <= len(pathSegs); i++ {
				if doMatchSegments(patternSegs, pi+1, pathSegs, i, steps) {
					return true
				}
			}
			return false
		}
		if !matchSegment(seg, pathSegs[si]) {
			return false
		}
		pi++
		si++
	}

	// Consume trailing ** patterns.
	for pi < len(patternSegs) && patternSegs[pi] == "**" {
		pi++
	}

	return pi == len(patternSegs) && si == len(pathSegs)
}

// matchSegment matches a single path segment against a pattern segment using ? and *.
// An empty segment never matches a non-empty pattern.
func matchSegment(pattern, segment string) bool {
	if segment == "" && pattern != "" {
		return false
	}
	steps := 0
	return doMatchSegment(pattern, 0, segment, 0, &steps)
}

func doMatchSegment(pattern string, pi int, segment string, si int, steps *int) bool {
	for pi < len(pattern) && si < len(segment) {
		*steps++
		if *steps > maxMatchSteps {
			return false
		}
		switch pattern[pi] {
		case '?':
			pi++
			si++
		case '*':
			// * matches any characters within this segment.
			// If this is the last char in pattern, match rest of segment.
			if pi == len(pattern)-1 {
				return true
			}
			// Try matching * with 0, 1, 2, ... characters.
			for i := si; i <= len(segment); i++ {
				if doMatchSegment(pattern, pi+1, segment, i, steps) {
					return true
				}
			}
			return false
		default:
			if pattern[pi] != segment[si] {
				return false
			}
			pi++
			si++
		}
	}

	// Consume trailing * patterns.
	for pi < len(pattern) && pattern[pi] == '*' {
		pi++
	}

	return pi == len(pattern) && si == len(segment)
}

// regexMatcher matches paths using a regular expression.
type regexMatcher struct {
	re *regexp.Regexp
}

// Regex returns a matcher that matches paths against a regular expression.
func Regex(pattern string) (Matcher, error) {
	re, err := regexp.Compile(pattern)
	if err != nil {
		return nil, err
	}
	return &regexMatcher{re: re}, nil
}

func (m *regexMatcher) Match(path string) bool {
	return m.re.MatchString(path)
}
