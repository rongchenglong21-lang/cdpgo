package assistant

import "testing"

func TestMatchDomain(t *testing.T) {
	tests := []struct {
		host    string
		pattern string
		want    bool
	}{
		// Exact.
		{"api.baidu.com", "api.baidu.com", true},
		{"api.baidu.com", "baidu.com", false},

		// Wildcard.
		{"api.baidu.com", "*.baidu.com", true},
		{"www.baidu.com", "*.baidu.com", true},
		{"baidu.com", "*.baidu.com", true},
		{"api.google.com", "*.baidu.com", false},

		// Suffix (dot prefix).
		{"api.baidu.com", ".baidu.com", true},
		{"baidu.com", ".baidu.com", true},
		{"notbaidu.com", ".baidu.com", false},

		// Case insensitive.
		{"API.Baidu.COM", "*.baidu.com", true},

		// Host with leading dot (cookie format).
		{".baidu.com", "*.baidu.com", true},
		{".api.baidu.com", "*.baidu.com", true},

		// Edge cases.
		{"", "*.baidu.com", false},
		{"api.baidu.com", "", false},
	}

	for _, tt := range tests {
		got := MatchDomain(tt.host, tt.pattern)
		if got != tt.want {
			t.Errorf("MatchDomain(%q, %q) = %v, want %v", tt.host, tt.pattern, got, tt.want)
		}
	}
}
