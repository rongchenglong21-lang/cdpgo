package ax

import (
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// PageSnapshot holds the result of a JS-based accessibility tree snapshot.
// It maintains a mapping from ref IDs (e1, e2, ...) to Runtime objectIDs
// so that actions like Click and Fill can be performed by ref.
type PageSnapshot struct {
	tab  *tab.CdpTab
	Root *AXNode

	// refs maps ref ID ("e1") to Runtime objectID.
	refs map[string]string
}

// NewPageSnapshot captures an accessibility tree by injecting JavaScript into
// the page. Unlike Tree() which uses the CDP Accessibility domain, this
// approach traverses the DOM directly (similar to Playwright MCP) and assigns
// stable ref IDs (e1, e2, ...) to interactable elements.
func NewPageSnapshot(t *tab.CdpTab) (*PageSnapshot, error) {
	// Inject JS and get the tree + interactable elements array.
	result, err := t.Call("Runtime.evaluate", map[string]any{
		"expression":    snapshotJS,
		"returnByValue": false,
	})
	if err != nil {
		return nil, fmt.Errorf("snapshot evaluate: %w", err)
	}

	// The result has objectId pointing to {tree, interactables}.
	var evalResult struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails"`
	}
	if err := json.Unmarshal(result, &evalResult); err != nil {
		return nil, fmt.Errorf("snapshot parse eval: %w", err)
	}
	if evalResult.ExceptionDetails != nil {
		return nil, fmt.Errorf("snapshot js error: %s", evalResult.ExceptionDetails.Text)
	}

	containerID := evalResult.Result.ObjectID
	if containerID == "" {
		return nil, fmt.Errorf("snapshot: empty result objectId")
	}
	defer t.Call("Runtime.releaseObject", map[string]any{"objectId": containerID})

	// Get "tree" property (by value) and "interactables" property (by reference).
	treeJSON, err := getPropertyByValue(t, containerID, "tree")
	if err != nil {
		return nil, fmt.Errorf("snapshot get tree: %w", err)
	}
	interactablesID, err := getPropertyObjectID(t, containerID, "interactables")
	if err != nil {
		return nil, fmt.Errorf("snapshot get interactables: %w", err)
	}

	// Parse the tree JSON into AXNode.
	var jsTree jsNode
	if err := json.Unmarshal(treeJSON, &jsTree); err != nil {
		return nil, fmt.Errorf("snapshot parse tree: %w", err)
	}

	// Convert and assign refs.
	counter := 0
	refIndices := make(map[int]string) // iIdx → ref
	root := convertJSNode(&jsTree, &counter, refIndices)

	// Get objectIDs for each interactable element from the array.
	refs, err := resolveInteractableRefs(t, interactablesID, refIndices)
	if err != nil {
		// Release any already-resolved refs on error.
		for _, oid := range refs {
			t.Call("Runtime.releaseObject", map[string]any{"objectId": oid})
		}
		return nil, fmt.Errorf("snapshot resolve refs: %w", err)
	}

	// Release the interactables array.
	t.Call("Runtime.releaseObject", map[string]any{"objectId": interactablesID})

	return &PageSnapshot{
		tab:  t,
		Root: root,
		refs: refs,
	}, nil
}

// String returns the formatted accessibility tree text.
func (s *PageSnapshot) String() string {
	return Format(s.Root)
}

// Release frees all held Runtime objectIDs. Call this when done with the snapshot.
func (s *PageSnapshot) Release() {
	for _, oid := range s.refs {
		s.tab.Call("Runtime.releaseObject", map[string]any{"objectId": oid})
	}
	s.refs = nil
}

// resolveRef returns the objectID for a ref, or an error if not found.
func (s *PageSnapshot) resolveRef(ref string) (string, error) {
	oid, ok := s.refs[ref]
	if !ok {
		return "", fmt.Errorf("ref %q not found", ref)
	}
	return oid, nil
}

// jsNode is the JSON structure returned by the injected JS.
type jsNode struct {
	Role     string   `json:"role"`
	Name     string   `json:"name"`
	Value    string   `json:"value"`
	Text     string   `json:"text"`
	Level    int      `json:"level"`
	Disabled bool     `json:"disabled"`
	Required bool     `json:"required"`
	Readonly bool     `json:"readonly"`
	Checked  string   `json:"checked"`
	Expanded string   `json:"expanded"`
	Selected bool     `json:"selected"`
	Focused  bool     `json:"focused"`
	Invalid  bool     `json:"invalid"`
	Modal    bool     `json:"modal"`
	URL      string   `json:"url"`
	IIdx     *int     `json:"iIdx"`
	Children []jsNode `json:"children"`
}

// convertJSNode converts the JS tree to AXNode and assigns ref IDs.
func convertJSNode(js *jsNode, counter *int, refIndices map[int]string) *AXNode {
	node := &AXNode{
		Role:     js.Role,
		Name:     js.Name,
		Value:    js.Value,
		Level:    js.Level,
		Disabled: js.Disabled,
		Required: js.Required,
		Readonly: js.Readonly,
		Checked:  js.Checked,
		Expanded: js.Expanded,
		Selected: js.Selected,
		Focused:  js.Focused,
		Invalid:  js.Invalid,
		Modal:    js.Modal,
	}

	// Use text content as description for leaf nodes.
	if js.Text != "" && js.Name == "" {
		node.Name = js.Text
	} else if js.Text != "" {
		node.Description = js.Text
	}

	// Assign ref for interactable elements.
	if js.IIdx != nil {
		*counter++
		ref := "e" + strconv.Itoa(*counter)
		node.Ref = ref
		refIndices[*js.IIdx] = ref
	}

	for i := range js.Children {
		child := convertJSNode(&js.Children[i], counter, refIndices)
		if child != nil {
			node.Children = append(node.Children, child)
		}
	}

	return node
}

// getPropertyByValue gets a property from an object by value (JSON).
func getPropertyByValue(t *tab.CdpTab, objectID, propName string) (json.RawMessage, error) {
	fn := fmt.Sprintf("function() { return JSON.stringify(this.%s); }", propName)
	result, err := t.Call("Runtime.callFunctionOn", map[string]any{
		"functionDeclaration": fn,
		"objectId":            objectID,
		"returnByValue":       true,
	})
	if err != nil {
		return nil, err
	}

	var callResult struct {
		Result struct {
			Value json.RawMessage `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(result, &callResult); err != nil {
		return nil, err
	}

	// The value is a JSON string that was stringified, so unmarshal the string first.
	var jsonStr string
	if err := json.Unmarshal(callResult.Result.Value, &jsonStr); err != nil {
		return nil, err
	}
	return json.RawMessage(jsonStr), nil
}

// getPropertyObjectID gets a property's objectID (by reference).
func getPropertyObjectID(t *tab.CdpTab, objectID, propName string) (string, error) {
	fn := fmt.Sprintf("function() { return this.%s; }", propName)
	result, err := t.Call("Runtime.callFunctionOn", map[string]any{
		"functionDeclaration": fn,
		"objectId":            objectID,
		"returnByValue":       false,
	})
	if err != nil {
		return "", err
	}

	var callResult struct {
		Result struct {
			ObjectID string `json:"objectId"`
		} `json:"result"`
	}
	if err := json.Unmarshal(result, &callResult); err != nil {
		return "", err
	}
	if callResult.Result.ObjectID == "" {
		return "", fmt.Errorf("property %q has no objectId", propName)
	}
	return callResult.Result.ObjectID, nil
}

// resolveInteractableRefs maps ref IDs to objectIDs by reading the interactables array.
func resolveInteractableRefs(t *tab.CdpTab, arrayObjectID string, refIndices map[int]string) (map[string]string, error) {
	if len(refIndices) == 0 {
		return map[string]string{}, nil
	}

	// Get array properties to extract individual element objectIDs.
	propsResult, err := t.Call("Runtime.getProperties", map[string]any{
		"objectId":               arrayObjectID,
		"ownProperties":          true,
		"accessorPropertiesOnly": false,
	})
	if err != nil {
		return nil, err
	}

	var props struct {
		Result []struct {
			Name  string `json:"name"`
			Value struct {
				Type     string `json:"type"`
				ObjectID string `json:"objectId"`
			} `json:"value"`
		} `json:"result"`
	}
	if err := json.Unmarshal(propsResult, &props); err != nil {
		return nil, err
	}

	refs := make(map[string]string, len(refIndices))
	for _, p := range props.Result {
		idx, err := strconv.Atoi(p.Name)
		if err != nil {
			continue
		}
		ref, ok := refIndices[idx]
		if !ok || p.Value.ObjectID == "" {
			continue
		}
		refs[ref] = p.Value.ObjectID
	}

	return refs, nil
}
