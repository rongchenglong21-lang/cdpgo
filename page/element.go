package page

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/rongchenglong21-lang/cdpgo/conn"
	"github.com/rongchenglong21-lang/cdpgo/input"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// ErrNotFound is returned when an element is not found.
var ErrNotFound = errors.New("element not found")

// ErrStaleElement is returned when the element's remote object reference
// has been invalidated, typically because the page has navigated.
var ErrStaleElement = errors.New("stale element reference: page may have navigated since the element was queried")

// CdpElement represents a DOM element on the page.
type CdpElement struct {
	tab      *tab.CdpTab
	objectID string
}

// Query finds a single element matching the CSS selector.
func Query(t *tab.CdpTab, selector string) (*CdpElement, error) {
	expr := fmt.Sprintf(`document.querySelector(%q)`, selector)
	result, err := t.Call("Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": false,
	})
	if err != nil {
		return nil, err
	}

	var evalResult struct {
		Result struct {
			Type     string `json:"type"`
			Subtype  string `json:"subtype"`
			ObjectID string `json:"objectId"`
		} `json:"result"`
		ExceptionDetails *jsException `json:"exceptionDetails,omitempty"`
	}
	if err := json.Unmarshal(result, &evalResult); err != nil {
		return nil, err
	}

	if evalResult.ExceptionDetails != nil {
		return nil, fmt.Errorf("query %q: js exception: %s", selector, evalResult.ExceptionDetails.message())
	}

	if evalResult.Result.Subtype == "null" || evalResult.Result.ObjectID == "" {
		return nil, ErrNotFound
	}

	return &CdpElement{
		tab:      t,
		objectID: evalResult.Result.ObjectID,
	}, nil
}

// QueryAll finds all elements matching the CSS selector.
func QueryAll(t *tab.CdpTab, selector string) ([]*CdpElement, error) {
	expr := fmt.Sprintf(`Array.from(document.querySelectorAll(%q))`, selector)
	result, err := t.Call("Runtime.evaluate", map[string]any{
		"expression":    expr,
		"returnByValue": false,
	})
	if err != nil {
		return nil, err
	}

	var evalResult struct {
		Result struct {
			Type     string `json:"type"`
			ObjectID string `json:"objectId"`
		} `json:"result"`
		ExceptionDetails *jsException `json:"exceptionDetails,omitempty"`
	}
	if err := json.Unmarshal(result, &evalResult); err != nil {
		return nil, err
	}

	if evalResult.ExceptionDetails != nil {
		return nil, fmt.Errorf("queryAll %q: js exception: %s", selector, evalResult.ExceptionDetails.message())
	}

	if evalResult.Result.ObjectID == "" {
		return nil, nil
	}

	arrayObjectID := evalResult.Result.ObjectID

	// Release the intermediate array object when done.
	defer t.Call("Runtime.releaseObject", map[string]any{
		"objectId": arrayObjectID,
	})

	// Get array properties to extract individual elements.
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

	type indexedElement struct {
		index int
		elem  *CdpElement
	}
	var indexed []indexedElement
	for _, p := range props.Result {
		idx, err := strconv.Atoi(p.Name)
		if err != nil {
			continue // skip non-numeric properties (length, __proto__, etc.)
		}
		if p.Value.Type == "object" && p.Value.ObjectID != "" {
			indexed = append(indexed, indexedElement{
				index: idx,
				elem: &CdpElement{
					tab:      t,
					objectID: p.Value.ObjectID,
				},
			})
		}
	}

	// Sort by numeric index to guarantee DOM order.
	sort.Slice(indexed, func(i, j int) bool {
		return indexed[i].index < indexed[j].index
	})

	elements := make([]*CdpElement, len(indexed))
	for i, ie := range indexed {
		elements[i] = ie.elem
	}
	return elements, nil
}

// WaitFor waits for an element matching the CSS selector to appear.
// It tolerates transient CDP errors (e.g., during page navigation) and keeps polling.
// It stops early if the session is closed.
func WaitFor(t *tab.CdpTab, selector string, opts ...WaitOption) (*CdpElement, error) {
	if t == nil {
		return nil, fmt.Errorf("wait for element: nil tab")
	}
	if selector == "" {
		return nil, fmt.Errorf("wait for element: empty selector")
	}
	o := defaultWaitOptions()
	for _, fn := range opts {
		fn(o)
	}
	if o.timeout <= 0 {
		return nil, fmt.Errorf("wait for %q: timeout must be positive", selector)
	}
	if o.pollInterval <= 0 {
		return nil, fmt.Errorf("wait for %q: poll interval must be positive", selector)
	}

	var lastErr error
	deadline := time.Now().Add(o.timeout)
	for {
		el, err := Query(t, selector)
		if err == nil {
			return el, nil
		}
		lastErr = err
		// Stop retrying on permanent errors (session closed).
		if errors.Is(err, conn.ErrClosed) {
			return nil, fmt.Errorf("wait for %q: %w", selector, err)
		}
		if time.Now().After(deadline) {
			return nil, fmt.Errorf("wait for %q: %w", selector, lastErr)
		}
		select {
		case <-time.After(o.pollInterval):
		case <-t.Session().Done():
			return nil, fmt.Errorf("wait for %q: session closed", selector)
		}
	}
}

// Click clicks the element by computing its center coordinates.
func (e *CdpElement) Click() error {
	x, y, err := e.center()
	if err != nil {
		return err
	}
	return input.Click(e.tab, x, y)
}

// Fill clears and types a value into an input/textarea or contenteditable element.
func (e *CdpElement) Fill(value string) error {
	// Focus and select all content using JS (works for both input/textarea and contenteditable).
	if _, err := e.callFunction(`function() {
		this.focus();
		if (typeof this.select === 'function') {
			this.select();
		} else if (window.getSelection) {
			var range = document.createRange();
			range.selectNodeContents(this);
			var sel = window.getSelection();
			sel.removeAllRanges();
			sel.addRange(range);
		}
	}`); err != nil {
		return err
	}

	// Delete selected content.
	if err := input.Press(e.tab, "Backspace"); err != nil {
		return err
	}

	// Type the new value.
	return input.Type(e.tab, value)
}

// Text returns the element's text content.
func (e *CdpElement) Text() (string, error) {
	raw, err := e.callFunctionReturnValue("function() { return this.innerText; }")
	if err != nil {
		return "", err
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return s, nil
}

// InnerHTML returns the element's innerHTML.
func (e *CdpElement) InnerHTML() (string, error) {
	raw, err := e.callFunctionReturnValue("function() { return this.innerHTML; }")
	if err != nil {
		return "", err
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return s, nil
}

// Attribute returns the value of the named attribute.
func (e *CdpElement) Attribute(name string) (string, error) {
	fn := fmt.Sprintf("function() { return this.getAttribute(%q); }", name)
	raw, err := e.callFunctionReturnValue(fn)
	if err != nil {
		return "", err
	}
	var s string
	if err := json.Unmarshal(raw, &s); err != nil {
		return "", err
	}
	return s, nil
}

func (e *CdpElement) center() (float64, float64, error) {
	raw, err := e.callFunctionReturnValue(`function() {
		var rect = this.getBoundingClientRect();
		return {x: rect.x + rect.width / 2, y: rect.y + rect.height / 2};
	}`)
	if err != nil {
		return 0, 0, err
	}

	var point struct {
		X float64 `json:"x"`
		Y float64 `json:"y"`
	}
	if err := json.Unmarshal(raw, &point); err != nil {
		return 0, 0, err
	}
	return point.X, point.Y, nil
}

func (e *CdpElement) callFunction(fn string) (json.RawMessage, error) {
	result, err := e.tab.Call("Runtime.callFunctionOn", map[string]any{
		"functionDeclaration": fn,
		"objectId":            e.objectID,
	})
	if err != nil {
		return nil, e.wrapStaleError(err)
	}
	var parsed struct {
		ExceptionDetails *jsException `json:"exceptionDetails,omitempty"`
	}
	if json.Unmarshal(result, &parsed) == nil && parsed.ExceptionDetails != nil {
		return nil, e.wrapStaleError(fmt.Errorf("js exception: %s", parsed.ExceptionDetails.message()))
	}
	return result, nil
}

func (e *CdpElement) callFunctionReturnValue(fn string) (json.RawMessage, error) {
	result, err := e.tab.Call("Runtime.callFunctionOn", map[string]any{
		"functionDeclaration": fn,
		"objectId":            e.objectID,
		"returnByValue":       true,
	})
	if err != nil {
		return nil, e.wrapStaleError(err)
	}

	var callResult struct {
		Result struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *jsException `json:"exceptionDetails,omitempty"`
	}
	if err := json.Unmarshal(result, &callResult); err != nil {
		return nil, err
	}
	if callResult.ExceptionDetails != nil {
		return nil, e.wrapStaleError(fmt.Errorf("js exception: %s", callResult.ExceptionDetails.message()))
	}
	// Return JSON "null" for undefined/null so callers can json.Unmarshal safely.
	if callResult.Result.Type == "undefined" || len(callResult.Result.Value) == 0 {
		return json.RawMessage("null"), nil
	}
	return callResult.Result.Value, nil
}

func (e *CdpElement) wrapStaleError(err error) error {
	msg := err.Error()
	if strings.Contains(msg, "Cannot find context") ||
		strings.Contains(msg, "Could not find object") ||
		strings.Contains(msg, "objectId is not available") {
		return fmt.Errorf("%w: %v", ErrStaleElement, err)
	}
	return err
}

// jsException mirrors CDP Runtime.ExceptionDetails for error extraction.
type jsException struct {
	Text      string `json:"text"`
	Exception struct {
		Description string `json:"description"`
	} `json:"exception"`
}

func (e *jsException) message() string {
	if e.Exception.Description != "" {
		return e.Exception.Description
	}
	return e.Text
}
