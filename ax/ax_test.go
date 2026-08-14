package ax

import (
	"encoding/json"
	"testing"
)

func TestBuildTree_Basic(t *testing.T) {
	nodes := []cdpAXNode{
		{
			NodeID:   "1",
			Role:     &cdpAXValue{Type: "role", Value: mustJSON("document")},
			Name:     &cdpAXValue{Type: "computedString", Value: mustJSON("Test Page")},
			ChildIDs: []string{"2", "3"},
		},
		{
			NodeID:           "2",
			ParentID:         "1",
			Role:             &cdpAXValue{Type: "role", Value: mustJSON("heading")},
			Name:             &cdpAXValue{Type: "computedString", Value: mustJSON("Hello")},
			BackendDOMNodeID: 10,
			Properties: []cdpAXProp{
				{Name: "level", Value: cdpAXValue{Type: "integer", Value: mustJSON(2)}},
			},
		},
		{
			NodeID:           "3",
			ParentID:         "1",
			Role:             &cdpAXValue{Type: "role", Value: mustJSON("button")},
			Name:             &cdpAXValue{Type: "computedString", Value: mustJSON("Click me")},
			BackendDOMNodeID: 11,
		},
	}

	root := buildTree(nodes, &options{filter: false})
	if root == nil {
		t.Fatal("expected non-nil root")
	}
	if root.Role != "document" {
		t.Errorf("root role = %q, want %q", root.Role, "document")
	}
	if root.Name != "Test Page" {
		t.Errorf("root name = %q, want %q", root.Name, "Test Page")
	}
	if len(root.Children) != 2 {
		t.Fatalf("root children = %d, want 2", len(root.Children))
	}

	h := root.Children[0]
	if h.Role != "heading" || h.Name != "Hello" || h.Level != 2 {
		t.Errorf("heading = {role:%q name:%q level:%d}, want {heading Hello 2}", h.Role, h.Name, h.Level)
	}
	if h.BackendNodeID != 10 {
		t.Errorf("heading backendNodeID = %d, want 10", h.BackendNodeID)
	}

	btn := root.Children[1]
	if btn.Role != "button" || btn.Name != "Click me" {
		t.Errorf("button = {role:%q name:%q}, want {button Click me}", btn.Role, btn.Name)
	}
}

func TestBuildTree_FilterIgnored(t *testing.T) {
	nodes := []cdpAXNode{
		{
			NodeID:   "1",
			Role:     &cdpAXValue{Type: "role", Value: mustJSON("document")},
			Name:     &cdpAXValue{Type: "computedString", Value: mustJSON("Page")},
			ChildIDs: []string{"2"},
		},
		{
			NodeID:   "2",
			ParentID: "1",
			Ignored:  true,
			ChildIDs: []string{"3"},
		},
		{
			NodeID:   "3",
			ParentID: "2",
			Role:     &cdpAXValue{Type: "role", Value: mustJSON("link")},
			Name:     &cdpAXValue{Type: "computedString", Value: mustJSON("Home")},
		},
	}

	root := buildTree(nodes, &options{filter: true})
	if root == nil {
		t.Fatal("expected non-nil root")
	}
	// The ignored node should be removed and its child promoted.
	if len(root.Children) != 1 {
		t.Fatalf("root children = %d, want 1", len(root.Children))
	}
	link := root.Children[0]
	if link.Role != "link" || link.Name != "Home" {
		t.Errorf("child = {role:%q name:%q}, want {link Home}", link.Role, link.Name)
	}
}

func TestBuildTree_FilterEmptyLeaf(t *testing.T) {
	nodes := []cdpAXNode{
		{
			NodeID:   "1",
			Role:     &cdpAXValue{Type: "role", Value: mustJSON("document")},
			Name:     &cdpAXValue{Type: "computedString", Value: mustJSON("Page")},
			ChildIDs: []string{"2", "3"},
		},
		{
			NodeID:   "2",
			ParentID: "1",
			Role:     &cdpAXValue{Type: "role", Value: mustJSON("generic")},
			// No name, value, or children — should be filtered.
		},
		{
			NodeID:   "3",
			ParentID: "1",
			Role:     &cdpAXValue{Type: "role", Value: mustJSON("button")},
			Name:     &cdpAXValue{Type: "computedString", Value: mustJSON("OK")},
		},
	}

	root := buildTree(nodes, &options{filter: true})
	if len(root.Children) != 1 {
		t.Fatalf("root children = %d, want 1", len(root.Children))
	}
	if root.Children[0].Role != "button" {
		t.Errorf("child role = %q, want button", root.Children[0].Role)
	}
}

func TestBuildTree_Properties(t *testing.T) {
	nodes := []cdpAXNode{
		{
			NodeID: "1",
			Role:   &cdpAXValue{Type: "role", Value: mustJSON("checkbox")},
			Name:   &cdpAXValue{Type: "computedString", Value: mustJSON("Accept terms")},
			Properties: []cdpAXProp{
				{Name: "checked", Value: cdpAXValue{Type: "tristate", Value: mustJSON("mixed")}},
				{Name: "disabled", Value: cdpAXValue{Type: "boolean", Value: mustJSON("true")}},
				{Name: "required", Value: cdpAXValue{Type: "boolean", Value: mustJSON("true")}},
				{Name: "focused", Value: cdpAXValue{Type: "boolean", Value: mustJSON("true")}},
			},
		},
	}

	root := buildTree(nodes, &options{filter: false})
	if root.Checked != "mixed" {
		t.Errorf("checked = %q, want mixed", root.Checked)
	}
	if !root.Disabled {
		t.Error("expected disabled = true")
	}
	if !root.Required {
		t.Error("expected required = true")
	}
	if !root.Focused {
		t.Error("expected focused = true")
	}
}

func TestFormat_Basic(t *testing.T) {
	tree := &AXNode{
		Role: "document",
		Name: "Test Page",
		Children: []*AXNode{
			{Role: "heading", Name: "Welcome", Level: 1},
			{
				Role: "navigation",
				Name: "Main",
				Children: []*AXNode{
					{Role: "link", Name: "Home", Value: "/"},
					{Role: "link", Name: "About", Value: "/about"},
				},
			},
			{Role: "textbox", Name: "Search", Value: "", Required: true},
			{Role: "button", Name: "Submit", Disabled: true},
		},
	}

	got := Format(tree)
	want := `[document "Test Page"]
  [heading level=1 "Welcome"]
  [navigation "Main"]
    [link "Home"] value="/"
    [link "About"] value="/about"
  [textbox "Search"] required
  [button "Submit"] disabled
`
	if got != want {
		t.Errorf("Format output mismatch.\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestFormat_TransparentNode(t *testing.T) {
	tree := &AXNode{
		Role: "generic",
		Children: []*AXNode{
			{Role: "button", Name: "OK"},
		},
	}

	got := Format(tree)
	// Transparent generic node with single child should be skipped.
	want := "[button \"OK\"]\n"
	if got != want {
		t.Errorf("Format output = %q, want %q", got, want)
	}
}

func TestFormat_WithMaxLength(t *testing.T) {
	tree := &AXNode{
		Role: "button",
		Name: "This is a very long button name that should be truncated",
	}

	got := Format(tree, WithMaxLength(20))
	want := "[button \"This is a very lo...\"]\n"
	if got != want {
		t.Errorf("Format output = %q, want %q", got, want)
	}
}

func TestFormat_StateAnnotations(t *testing.T) {
	tree := &AXNode{
		Role:     "checkbox",
		Name:     "Terms",
		Checked:  "true",
		Focused:  true,
		Selected: true,
		Modal:    true,
		Invalid:  true,
	}

	got := Format(tree)
	want := "[checkbox \"Terms\"] focused checked=true selected modal invalid\n"
	if got != want {
		t.Errorf("Format output = %q, want %q", got, want)
	}
}

func TestTruncate(t *testing.T) {
	tests := []struct {
		s      string
		maxLen int
		want   string
	}{
		{"hello", 0, "hello"},
		{"hello", 10, "hello"},
		{"hello", 5, "hello"},
		{"hello world", 8, "hello..."},
		{"abc", 2, "ab"},
	}
	for _, tt := range tests {
		got := truncate(tt.s, tt.maxLen)
		if got != tt.want {
			t.Errorf("truncate(%q, %d) = %q, want %q", tt.s, tt.maxLen, got, tt.want)
		}
	}
}

func TestBuildTree_Empty(t *testing.T) {
	root := buildTree(nil, &options{filter: false})
	if root != nil {
		t.Errorf("expected nil root for empty nodes")
	}
}

func TestFormat_Nil(t *testing.T) {
	got := Format(nil)
	if got != "" {
		t.Errorf("Format(nil) = %q, want empty", got)
	}
}

func TestFormat_WithNodeIDs(t *testing.T) {
	tree := &AXNode{
		Role:          "document",
		Name:          "Page",
		BackendNodeID: 1,
		Children: []*AXNode{
			{Role: "button", Name: "OK", BackendNodeID: 42},
		},
	}

	got := Format(tree, WithNodeIDs(true))
	want := "[document \"Page\"] ref=1\n  [button \"OK\"] ref=42\n"
	if got != want {
		t.Errorf("Format WithNodeIDs mismatch.\ngot:\n%s\nwant:\n%s", got, want)
	}

	// Without node IDs (default), ref should not appear.
	got2 := Format(tree)
	want2 := "[document \"Page\"]\n  [button \"OK\"]\n"
	if got2 != want2 {
		t.Errorf("Format default mismatch.\ngot:\n%s\nwant:\n%s", got2, want2)
	}
}

func TestTruncate_Unicode(t *testing.T) {
	// Chinese text: 5 runes, each 3 bytes
	s := "你好世界啊"
	got := truncate(s, 4)
	want := "你..."
	if got != want {
		t.Errorf("truncate(%q, 4) = %q, want %q", s, got, want)
	}

	// Should not truncate when within limit
	got2 := truncate(s, 5)
	if got2 != s {
		t.Errorf("truncate(%q, 5) = %q, want %q", s, got2, s)
	}
}

func mustJSON(v any) json.RawMessage {
	b, err := json.Marshal(v)
	if err != nil {
		panic(err)
	}
	return b
}
