package ax

// AXNode represents a node in the accessibility tree.
type AXNode struct {
	// Role is the accessible role (e.g., "button", "link", "heading", "textbox").
	Role string
	// Name is the computed accessible name.
	Name string
	// Value is the current value (e.g., input field content).
	Value string
	// Description is the accessible description.
	Description string
	// Level is the heading level (1-6) for heading roles, 0 otherwise.
	Level int
	// Checked is the checked state for checkboxes/radios: "true", "false", "mixed", or empty.
	Checked string
	// Disabled indicates whether the element is disabled.
	Disabled bool
	// Required indicates whether the element is required.
	Required bool
	// Expanded is the expanded state: "true", "false", or empty if not applicable.
	Expanded string
	// Selected indicates whether the element is selected.
	Selected bool
	// Focused indicates whether the element has focus.
	Focused bool
	// Modal indicates whether the element is a modal dialog.
	Modal bool
	// Readonly indicates whether the element is read-only.
	Readonly bool
	// Autocomplete is the autocomplete attribute value for input elements.
	Autocomplete string
	// Invalid indicates whether the element has an invalid value.
	Invalid bool
	// KeyShortcuts is the keyboard shortcut string.
	KeyShortcuts string

	// BackendNodeID is the DOM backend node ID, useful for locating the element.
	BackendNodeID int

	// Ref is the element reference ID (e.g., "e1", "e2") assigned by PageSnapshot
	// for interactable elements. Used by LLM agents to reference elements.
	Ref string

	// Ignored indicates the node is ignored in the accessibility tree.
	Ignored bool
	// IgnoredReasons lists reasons why this node is ignored.
	IgnoredReasons []string

	// Children contains the child nodes.
	Children []*AXNode
}
