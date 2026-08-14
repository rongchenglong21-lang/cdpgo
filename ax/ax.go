package ax

import (
	"encoding/json"
	"fmt"

	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// Tree returns the full accessibility tree for the page.
// By default it filters out ignored and empty nodes. Use WithFilter(false) to
// get the raw tree.
func Tree(t *tab.CdpTab, opts ...Option) (*AXNode, error) {
	o := defaultOptions()
	for _, fn := range opts {
		fn(o)
	}

	params := map[string]any{}
	if o.depth > 0 {
		params["depth"] = o.depth
	}

	result, err := t.Call("Accessibility.getFullAXTree", params)
	if err != nil {
		return nil, fmt.Errorf("get accessibility tree: %w", err)
	}

	var resp struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("parse accessibility tree: %w", err)
	}

	return buildTree(resp.Nodes, o), nil
}

// Snapshot returns a partial accessibility tree rooted at the given
// backend DOM node ID. The backendNodeID can be obtained from AXNode.BackendNodeID
// after calling Tree. This is faster than Tree for large pages when you
// only need a subtree.
func Snapshot(t *tab.CdpTab, backendNodeID int, opts ...Option) (*AXNode, error) {
	if backendNodeID <= 0 {
		return nil, fmt.Errorf("invalid backendNodeId: %d", backendNodeID)
	}
	return partialTree(t, map[string]any{"backendNodeId": backendNodeID}, opts)
}

// SnapshotSelector returns a partial accessibility tree rooted at the first
// element matching the CSS selector. It resolves the selector to a Runtime
// object ID and calls Accessibility.getPartialAXTree.
//
// Usage:
//
//	tree, err := ax.SnapshotSelector(t, "nav.main-menu")
func SnapshotSelector(t *tab.CdpTab, selector string, opts ...Option) (*AXNode, error) {
	objectID, err := resolveSelector(t, selector)
	if err != nil {
		return nil, err
	}
	defer t.Call("Runtime.releaseObject", map[string]any{"objectId": objectID})
	return partialTree(t, map[string]any{"objectId": objectID}, opts)
}

// resolveSelector evaluates a CSS selector and returns the Runtime object ID.
func resolveSelector(t *tab.CdpTab, selector string) (string, error) {
	expr := fmt.Sprintf(`document.querySelector(%q)`, selector)
	result, err := t.Call("Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": false,
	})
	if err != nil {
		return "", fmt.Errorf("resolve selector %q: %w", selector, err)
	}

	var evalResult struct {
		Result struct {
			Subtype  string `json:"subtype"`
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := json.Unmarshal(result, &evalResult); err != nil {
		return "", err
	}
	if evalResult.Result.Subtype == "null" || evalResult.Result.ObjectID == "" {
		return "", fmt.Errorf("selector %q: element not found", selector)
	}
	return evalResult.Result.ObjectID, nil
}

// partialTree is the shared implementation for Snapshot and SnapshotSelector.
func partialTree(t *tab.CdpTab, target map[string]any, opts []Option) (*AXNode, error) {
	o := defaultOptions()
	for _, fn := range opts {
		fn(o)
	}

	params := make(map[string]any, len(target)+1)
	for k, v := range target {
		params[k] = v
	}
	if o.depth > 0 {
		params["depth"] = o.depth
	}

	result, err := t.Call("Accessibility.getPartialAXTree", params)
	if err != nil {
		return nil, fmt.Errorf("get partial accessibility tree: %w", err)
	}

	var resp struct {
		Nodes []cdpAXNode `json:"nodes"`
	}
	if err := json.Unmarshal(result, &resp); err != nil {
		return nil, fmt.Errorf("parse partial accessibility tree: %w", err)
	}

	return buildTree(resp.Nodes, o), nil
}

// cdpAXNode is the raw CDP Accessibility.AXNode structure.
type cdpAXNode struct {
	NodeID           string       `json:"nodeId"`
	Ignored          bool         `json:"ignored"`
	IgnoredReasons   []cdpAXValue `json:"ignoredReasons"`
	Role             *cdpAXValue  `json:"role"`
	Name             *cdpAXValue  `json:"name"`
	Description      *cdpAXValue  `json:"description"`
	Value            *cdpAXValue  `json:"value"`
	Properties       []cdpAXProp  `json:"properties"`
	ChildIDs         []string     `json:"childIds"`
	ParentID         string       `json:"parentId"`
	BackendDOMNodeID int          `json:"backendDOMNodeId"`
}

type cdpAXValue struct {
	Type  string          `json:"type"`
	Value json.RawMessage `json:"value"`
}

func (v *cdpAXValue) str() string {
	if v == nil || len(v.Value) == 0 {
		return ""
	}
	var s string
	if json.Unmarshal(v.Value, &s) == nil {
		return s
	}
	// CDP boolean/numeric properties arrive as raw JSON true/false/123.
	// Return the literal representation so callers can compare against "true" etc.
	return string(v.Value)
}

type cdpAXProp struct {
	Name  string     `json:"name"`
	Value cdpAXValue `json:"value"`
}

func buildTree(nodes []cdpAXNode, o *options) *AXNode {
	if len(nodes) == 0 {
		return nil
	}

	// Build a map from nodeId -> converted AXNode.
	nodeMap := make(map[string]*AXNode, len(nodes))
	cdpMap := make(map[string]*cdpAXNode, len(nodes))

	for i := range nodes {
		cn := &nodes[i]
		cdpMap[cn.NodeID] = cn
		nodeMap[cn.NodeID] = convertNode(cn)
	}

	// Link children.
	for _, cn := range nodes {
		parent := nodeMap[cn.NodeID]
		for _, childID := range cn.ChildIDs {
			if child, ok := nodeMap[childID]; ok {
				parent.Children = append(parent.Children, child)
			}
		}
	}

	// Find root: the first node with no parentId, or simply the first node.
	var root *AXNode
	for _, cn := range nodes {
		if cn.ParentID == "" {
			root = nodeMap[cn.NodeID]
			break
		}
	}
	if root == nil && len(nodes) > 0 {
		root = nodeMap[nodes[0].NodeID]
	}

	if o.filter {
		root = filterTree(root)
	}

	return root
}

func convertNode(cn *cdpAXNode) *AXNode {
	node := &AXNode{
		Role:          valueStr(cn.Role),
		Name:          valueStr(cn.Name),
		Description:   valueStr(cn.Description),
		Value:         valueStr(cn.Value),
		Ignored:       cn.Ignored,
		BackendNodeID: cn.BackendDOMNodeID,
	}

	for _, r := range cn.IgnoredReasons {
		node.IgnoredReasons = append(node.IgnoredReasons, r.str())
	}

	// Extract well-known properties.
	for _, p := range cn.Properties {
		val := p.Value.str()
		switch p.Name {
		case "level":
			var n int
			if json.Unmarshal(p.Value.Value, &n) == nil {
				node.Level = n
			}
		case "checked":
			node.Checked = val
		case "disabled":
			node.Disabled = val == "true"
		case "required":
			node.Required = val == "true"
		case "expanded":
			node.Expanded = val
		case "selected":
			node.Selected = val == "true"
		case "focused":
			node.Focused = val == "true"
		case "modal":
			node.Modal = val == "true"
		case "readonly":
			node.Readonly = val == "true"
		case "autocomplete":
			node.Autocomplete = val
		case "invalid":
			node.Invalid = val == "true"
		case "keyshortcuts":
			node.KeyShortcuts = val
		}
	}

	return node
}

func valueStr(v *cdpAXValue) string {
	if v == nil {
		return ""
	}
	return v.str()
}

// filterTree removes ignored nodes and nodes without meaningful content,
// promoting their children upward.
func filterTree(node *AXNode) *AXNode {
	if node == nil {
		return nil
	}

	// Recursively filter children first.
	var filtered []*AXNode
	for _, child := range node.Children {
		result := filterTree(child)
		if result != nil {
			filtered = append(filtered, result)
		}
	}
	node.Children = filtered

	// Remove ignored nodes but keep their children.
	if node.Ignored {
		switch len(node.Children) {
		case 0:
			return nil
		case 1:
			return node.Children[0]
		default:
			// Multiple children: wrap them in a generic group.
			node.Ignored = false
			node.Role = "group"
			return node
		}
	}

	// Remove leaf nodes that have no meaningful role.
	if len(node.Children) == 0 && isEmptyLeaf(node) {
		return nil
	}

	return node
}

// isEmptyLeaf returns true if a leaf node has no meaningful content.
func isEmptyLeaf(node *AXNode) bool {
	if node.Name != "" || node.Value != "" || node.Description != "" {
		return false
	}
	switch node.Role {
	case "none", "generic", "InlineTextBox", "LineBreak", "StaticText", "":
		return true
	}
	return false
}
