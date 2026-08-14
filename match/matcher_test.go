package match

import "testing"

func TestExact(t *testing.T) {
	m := Exact("/api/users")

	tests := []struct {
		path string
		want bool
	}{
		{"/api/users", true},
		{"/api/users/", false},
		{"/api/user", false},
		{"/api/users/1", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := m.Match(tt.path); got != tt.want {
			t.Errorf("Exact(%q).Match(%q) = %v, want %v", "/api/users", tt.path, got, tt.want)
		}
	}
}

func TestPrefix(t *testing.T) {
	m := Prefix("/api/")

	tests := []struct {
		path string
		want bool
	}{
		{"/api/users", true},
		{"/api/", true},
		{"/api/v1/items", true},
		{"/api", false},
		{"/other", false},
		{"", false},
	}

	for _, tt := range tests {
		if got := m.Match(tt.path); got != tt.want {
			t.Errorf("Prefix(%q).Match(%q) = %v, want %v", "/api/", tt.path, got, tt.want)
		}
	}
}

func TestWildcard(t *testing.T) {
	tests := []struct {
		pattern string
		path    string
		want    bool
	}{
		// Single * matches within a segment
		{"/api/*/list", "/api/v1/list", true},
		{"/api/*/list", "/api/v2/list", true},
		{"/api/*/list", "/api/v1/v2/list", false},
		{"/api/*/list", "/api//list", false},

		// ** matches zero or more segments
		{"/api/**/users", "/api/users", true},
		{"/api/**/users", "/api/v1/users", true},
		{"/api/**/users", "/api/v1/v2/users", true},
		{"/api/**/users", "/api/v1/v2/v3/users", true},
		{"/api/**/users", "/api/v1/items", false},

		// ? matches a single character
		{"/api/v?/list", "/api/v1/list", true},
		{"/api/v?/list", "/api/vA/list", true},
		{"/api/v?/list", "/api/v12/list", false},
		{"/api/v?/list", "/api/v/list", false},

		// Trailing **
		{"/api/**", "/api/anything", true},
		{"/api/**", "/api/a/b/c", true},
		{"/api/**", "/api", true},

		// Just **
		{"**", "/anything/at/all", true},
		{"**", "", true},

		// Combined patterns
		{"/api/*/items/**", "/api/v1/items/123", true},
		{"/api/*/items/**", "/api/v1/items/123/detail", true},
		{"/api/*/items/**", "/api/v1/items", true},
		{"/api/*/items/**", "/api/v1/v2/items/123", false},
	}

	for _, tt := range tests {
		m := Wildcard(tt.pattern)
		if got := m.Match(tt.path); got != tt.want {
			t.Errorf("Wildcard(%q).Match(%q) = %v, want %v", tt.pattern, tt.path, got, tt.want)
		}
	}
}

func TestRegex(t *testing.T) {
	m, err := Regex(`^/api/v\d+/users$`)
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		path string
		want bool
	}{
		{"/api/v1/users", true},
		{"/api/v2/users", true},
		{"/api/v123/users", true},
		{"/api/va/users", false},
		{"/api/v1/users/", false},
		{"/api/v1/items", false},
	}

	for _, tt := range tests {
		if got := m.Match(tt.path); got != tt.want {
			t.Errorf("Regex.Match(%q) = %v, want %v", tt.path, got, tt.want)
		}
	}
}

func TestRegexInvalid(t *testing.T) {
	_, err := Regex("[invalid")
	if err == nil {
		t.Error("expected error for invalid regex pattern")
	}
}
