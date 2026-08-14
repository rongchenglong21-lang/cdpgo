package ax

import (
	"fmt"
	"strings"
)

// Format converts an AXNode tree into a concise, human-readable text
// representation suitable for LLM consumption.
//
// Example output:
//
//	[document] Page Title
//	  [navigation] Main Nav
//	    [link "Home"] /
//	    [link "About"] /about
//	  [main]
//	    [heading level=1] Welcome
//	    [textbox "Search"] value=""
//	    [button "Submit"]
func Format(node *AXNode, opts ...FormatOption) string {
	if node == nil {
		return ""
	}
	o := defaultFormatOptions()
	for _, fn := range opts {
		fn(o)
	}

	var b strings.Builder
	formatNode(&b, node, 0, o)
	return b.String()
}

func formatNode(b *strings.Builder, node *AXNode, depth int, o *formatOptions) {
	if node == nil {
		return
	}

	// Skip generic/none wrapper nodes that only have one child.
	if isTransparent(node) && len(node.Children) == 1 {
		formatNode(b, node.Children[0], depth, o)
		return
	}

	indent := strings.Repeat(o.indent, depth)

	// Build the role tag.
	role := node.Role
	if role == "" {
		role = "unknown"
	}

	tag := role
	if node.Level > 0 {
		tag = fmt.Sprintf("%s level=%d", role, node.Level)
	}

	// Build name display.
	name := truncate(node.Name, o.maxLen)

	// Build the line.
	b.WriteString(indent)
	b.WriteByte('[')
	b.WriteString(tag)

	if name != "" {
		b.WriteString(fmt.Sprintf(" %q", name))
	}
	b.WriteByte(']')

	// Append element reference.
	if node.Ref != "" {
		b.WriteString(fmt.Sprintf(" [ref=%s]", node.Ref))
	} else if o.nodeIDs && node.BackendNodeID > 0 {
		b.WriteString(fmt.Sprintf(" ref=%d", node.BackendNodeID))
	}

	// Append state annotations.
	writeState(b, node)

	// Append value.
	if node.Value != "" {
		val := truncate(node.Value, o.maxLen)
		b.WriteString(fmt.Sprintf(" value=%q", val))
	}

	b.WriteByte('\n')

	// Recurse children.
	for _, child := range node.Children {
		formatNode(b, child, depth+1, o)
	}
}

func writeState(b *strings.Builder, node *AXNode) {
	if node.Disabled {
		b.WriteString(" disabled")
	}
	if node.Required {
		b.WriteString(" required")
	}
	if node.Readonly {
		b.WriteString(" readonly")
	}
	if node.Focused {
		b.WriteString(" focused")
	}
	if node.Checked != "" {
		b.WriteString(fmt.Sprintf(" checked=%s", node.Checked))
	}
	if node.Expanded != "" {
		b.WriteString(fmt.Sprintf(" expanded=%s", node.Expanded))
	}
	if node.Selected {
		b.WriteString(" selected")
	}
	if node.Modal {
		b.WriteString(" modal")
	}
	if node.Invalid {
		b.WriteString(" invalid")
	}
}

func isTransparent(node *AXNode) bool {
	if node.Name != "" || node.Value != "" {
		return false
	}
	switch node.Role {
	case "none", "generic", "":
		return true
	}
	return false
}

func truncate(s string, maxLen int) string {
	if maxLen <= 0 {
		return s
	}
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-3]) + "..."
}
