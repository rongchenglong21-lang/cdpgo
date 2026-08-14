package ax

import (
	"encoding/json"
	"testing"
)

func TestConvertJSNode_Basic(t *testing.T) {
	js := &jsNode{
		Role: "document",
		Name: "Test Page",
		Children: []jsNode{
			{Role: "heading", Name: "Welcome", Level: 1},
			{Role: "navigation", Name: "Nav", Children: []jsNode{
				{Role: "link", Name: "Home", IIdx: intPtr(0)},
				{Role: "link", Name: "About", IIdx: intPtr(1)},
			}},
			{Role: "textbox", Name: "Search", Value: "hello", IIdx: intPtr(2)},
			{Role: "button", Name: "Submit", IIdx: intPtr(3)},
		},
	}

	counter := 0
	refIndices := make(map[int]string)
	root := convertJSNode(js, &counter, refIndices)

	if root.Role != "document" || root.Name != "Test Page" {
		t.Errorf("root = {%q, %q}, want {document, Test Page}", root.Role, root.Name)
	}
	if len(root.Children) != 4 {
		t.Fatalf("root children = %d, want 4", len(root.Children))
	}

	// Heading: no ref.
	h := root.Children[0]
	if h.Ref != "" {
		t.Errorf("heading ref = %q, want empty", h.Ref)
	}
	if h.Level != 1 {
		t.Errorf("heading level = %d, want 1", h.Level)
	}

	// Links: e1, e2.
	link1 := root.Children[1].Children[0]
	link2 := root.Children[1].Children[1]
	if link1.Ref != "e1" {
		t.Errorf("link1 ref = %q, want e1", link1.Ref)
	}
	if link2.Ref != "e2" {
		t.Errorf("link2 ref = %q, want e2", link2.Ref)
	}

	// Textbox: e3.
	tb := root.Children[2]
	if tb.Ref != "e3" {
		t.Errorf("textbox ref = %q, want e3", tb.Ref)
	}
	if tb.Value != "hello" {
		t.Errorf("textbox value = %q, want hello", tb.Value)
	}

	// Button: e4.
	btn := root.Children[3]
	if btn.Ref != "e4" {
		t.Errorf("button ref = %q, want e4", btn.Ref)
	}

	// Check refIndices mapping.
	if counter != 4 {
		t.Errorf("counter = %d, want 4", counter)
	}
	expected := map[int]string{0: "e1", 1: "e2", 2: "e3", 3: "e4"}
	for idx, ref := range expected {
		if refIndices[idx] != ref {
			t.Errorf("refIndices[%d] = %q, want %q", idx, refIndices[idx], ref)
		}
	}
}

func TestConvertJSNode_DisabledNoRef(t *testing.T) {
	// Disabled elements should not get iIdx from JS, so no ref.
	js := &jsNode{
		Role:     "button",
		Name:     "Disabled",
		Disabled: true,
		// No IIdx because JS doesn't assign iIdx to disabled elements.
	}

	counter := 0
	refIndices := make(map[int]string)
	root := convertJSNode(js, &counter, refIndices)

	if root.Ref != "" {
		t.Errorf("disabled button ref = %q, want empty", root.Ref)
	}
	if !root.Disabled {
		t.Error("expected disabled = true")
	}
}

func TestConvertJSNode_TextContent(t *testing.T) {
	// When a leaf has text but no name, text becomes name.
	js := &jsNode{
		Role: "paragraph",
		Text: "Hello world",
	}

	counter := 0
	refIndices := make(map[int]string)
	root := convertJSNode(js, &counter, refIndices)

	if root.Name != "Hello world" {
		t.Errorf("name = %q, want %q", root.Name, "Hello world")
	}
}

func TestConvertJSNode_TextWithName(t *testing.T) {
	// When a node has both name and text, text goes to description.
	js := &jsNode{
		Role: "button",
		Name: "Click me",
		Text: "Extra info",
	}

	counter := 0
	refIndices := make(map[int]string)
	root := convertJSNode(js, &counter, refIndices)

	if root.Name != "Click me" {
		t.Errorf("name = %q, want %q", root.Name, "Click me")
	}
	if root.Description != "Extra info" {
		t.Errorf("description = %q, want %q", root.Description, "Extra info")
	}
}

func TestConvertJSNode_States(t *testing.T) {
	js := &jsNode{
		Role:     "checkbox",
		Name:     "Agree",
		Checked:  "mixed",
		Expanded: "true",
		Selected: true,
		Focused:  true,
		Required: true,
		Readonly: true,
		Invalid:  true,
		Modal:    true,
	}

	counter := 0
	refIndices := make(map[int]string)
	root := convertJSNode(js, &counter, refIndices)

	if root.Checked != "mixed" {
		t.Errorf("checked = %q, want mixed", root.Checked)
	}
	if root.Expanded != "true" {
		t.Errorf("expanded = %q, want true", root.Expanded)
	}
	if !root.Selected {
		t.Error("expected selected")
	}
	if !root.Focused {
		t.Error("expected focused")
	}
	if !root.Required {
		t.Error("expected required")
	}
	if !root.Readonly {
		t.Error("expected readonly")
	}
	if !root.Invalid {
		t.Error("expected invalid")
	}
	if !root.Modal {
		t.Error("expected modal")
	}
}

func TestFormat_WithRef(t *testing.T) {
	tree := &AXNode{
		Role: "document",
		Name: "Page",
		Children: []*AXNode{
			{Role: "textbox", Name: "Search", Ref: "e1", Required: true},
			{Role: "button", Name: "Go", Ref: "e2"},
			{Role: "heading", Name: "Title", Level: 1},
		},
	}

	got := Format(tree)
	want := `[document "Page"]
  [textbox "Search"] [ref=e1] required
  [button "Go"] [ref=e2]
  [heading level=1 "Title"]
`
	if got != want {
		t.Errorf("Format with ref mismatch.\ngot:\n%s\nwant:\n%s", got, want)
	}
}

func TestGetPropertyByValue_JSONParsing(t *testing.T) {
	// Test that the JSON roundtrip in convertJSNode works correctly.
	jsonStr := `{"role":"button","name":"OK","iIdx":0,"children":[{"role":"img","name":"icon"}]}`
	var js jsNode
	if err := json.Unmarshal([]byte(jsonStr), &js); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if js.Role != "button" || js.Name != "OK" {
		t.Errorf("parsed = {%q, %q}, want {button, OK}", js.Role, js.Name)
	}
	if js.IIdx == nil || *js.IIdx != 0 {
		t.Errorf("iIdx = %v, want 0", js.IIdx)
	}
	if len(js.Children) != 1 || js.Children[0].Role != "img" {
		t.Errorf("children = %v, want [{role:img}]", js.Children)
	}
}

func intPtr(i int) *int {
	return &i
}
