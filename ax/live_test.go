package ax_test

import (
	"fmt"
	"testing"

	"github.com/rongchenglong21-lang/cdpgo/ax"
	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// TestLiveAXTree connects to a Chrome instance on port 9222,
// attaches to the first tab, and prints the raw (unfiltered) accessibility tree.
//
// Prerequisites:
//
//	Start Chrome with: google-chrome --remote-debugging-port=9222
//
// Run:
//
//	go test -v -run TestLiveAXTree ./ax/
func TestLiveAXTree(t *testing.T) {
	const debugURL = "http://localhost:9222"

	b, err := browser.Attach(debugURL)
	if err != nil {
		t.Skipf("cannot connect to Chrome at %s: %v", debugURL, err)
	}
	defer b.Close()

	targets, err := tab.List(b)
	if err != nil {
		t.Fatalf("list targets: %v", err)
	}
	if len(targets) == 0 {
		t.Fatal("no tabs found")
	}

	first := targets[0]
	t.Logf("attaching to tab: %s (%s)", first.Title, first.URL)

	ct, err := tab.AttachTo(b, first.TargetID)
	if err != nil {
		t.Fatalf("attach to tab: %v", err)
	}

	// Get the raw unfiltered tree.
	tree, err := ax.Tree(ct, ax.WithFilter(false))
	if err != nil {
		t.Fatalf("get accessibility tree: %v", err)
	}

	// Print the raw tree structure.
	fmt.Println("=== Raw AX Tree ===")
	printTree(tree, 0)

	// Also print the formatted text version for comparison.
	fmt.Println("\n=== Formatted (filtered, with node IDs) ===")
	filtered, err := ax.Tree(ct)
	if err != nil {
		t.Fatalf("get filtered tree: %v", err)
	}
	fmt.Print(ax.Format(filtered, ax.WithNodeIDs(true)))

	// SnapshotSelector: get partial tree for the <body> element.
	fmt.Println("\n=== Snapshot of <body> via CSS selector ===")
	subtree, err := ax.SnapshotSelector(ct, "body")
	if err != nil {
		t.Fatalf("snapshot selector: %v", err)
	}
	fmt.Print(ax.Format(subtree, ax.WithNodeIDs(true)))

	// Snapshot by BackendNodeID: pick the first child's BackendNodeID from the full tree.
	if filtered != nil && len(filtered.Children) > 0 {
		nodeID := filtered.Children[0].BackendNodeID
		if nodeID > 0 {
			fmt.Printf("\n=== Snapshot of BackendNodeID=%d ===\n", nodeID)
			sub2, err := ax.Snapshot(ct, nodeID)
			if err != nil {
				t.Fatalf("snapshot backendNodeID: %v", err)
			}
			fmt.Print(ax.Format(sub2, ax.WithNodeIDs(true)))
		}
	}
}

func printTree(node *ax.AXNode, depth int) {
	if node == nil {
		return
	}
	indent := ""
	for i := 0; i < depth; i++ {
		indent += "  "
	}

	line := fmt.Sprintf("%s[%s]", indent, node.Role)
	if node.Name != "" {
		line += fmt.Sprintf(" name=%q", node.Name)
	}
	if node.Value != "" {
		line += fmt.Sprintf(" value=%q", node.Value)
	}
	if node.Ignored {
		line += " IGNORED"
	}
	if node.BackendNodeID > 0 {
		line += fmt.Sprintf(" nodeId=%d", node.BackendNodeID)
	}
	fmt.Println(line)

	for _, child := range node.Children {
		printTree(child, depth+1)
	}
}

// TestLivePageSnapshot tests the Playwright-style JS-based snapshot with ref IDs.
//
// Prerequisites:
//
//	Start Chrome with: google-chrome --remote-debugging-port=9222
//	Open any page with interactive elements (e.g., a search engine).
//
// Run:
//
//	go test -v -run TestLivePageSnapshot ./ax/
func TestLivePageSnapshot(t *testing.T) {
	const debugURL = "http://localhost:9222"

	b, err := browser.Attach(debugURL)
	if err != nil {
		t.Skipf("cannot connect to Chrome at %s: %v", debugURL, err)
	}
	defer b.Close()

	targets, err := tab.List(b)
	if err != nil {
		t.Fatalf("list targets: %v", err)
	}
	if len(targets) == 0 {
		t.Fatal("no tabs found")
	}

	first := targets[0]
	t.Logf("attaching to tab: %s (%s)", first.Title, first.URL)

	ct, err := tab.AttachTo(b, first.TargetID)
	if err != nil {
		t.Fatalf("attach to tab: %v", err)
	}

	// Take a JS-based page snapshot.
	snap, err := ax.NewPageSnapshot(ct)
	if err != nil {
		t.Fatalf("NewPageSnapshot: %v", err)
	}
	defer snap.Release()

	// Print the formatted snapshot with refs.
	fmt.Println("=== Page Snapshot (JS-based, with refs) ===")
	fmt.Print(snap.String())
}
