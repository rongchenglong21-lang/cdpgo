package ax

import (
	"encoding/json"
	"fmt"

	"github.com/rongchenglong21-lang/cdpgo/input"
)

// Click clicks the element identified by ref (e.g., "e1").
func (s *PageSnapshot) Click(ref string) error {
	x, y, err := s.center(ref)
	if err != nil {
		return fmt.Errorf("click %s: %w", ref, err)
	}
	return input.Click(s.tab, x, y)
}

// Fill clears and types a value into the element identified by ref.
// Works for input, textarea, and contenteditable elements.
func (s *PageSnapshot) Fill(ref string, value string) error {
	oid, err := s.resolveRef(ref)
	if err != nil {
		return fmt.Errorf("fill %s: %w", ref, err)
	}

	// Focus and select all content.
	_, err = s.callFunction(oid, `function() {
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
	}`)
	if err != nil {
		return fmt.Errorf("fill %s focus: %w", ref, err)
	}

	// Delete selected content.
	if err := input.Press(s.tab, "Backspace"); err != nil {
		return fmt.Errorf("fill %s clear: %w", ref, err)
	}

	// Type the new value.
	return input.Type(s.tab, value)
}

// Hover moves the mouse over the element identified by ref.
func (s *PageSnapshot) Hover(ref string) error {
	x, y, err := s.center(ref)
	if err != nil {
		return fmt.Errorf("hover %s: %w", ref, err)
	}
	return input.Move(s.tab, x, y)
}

// Select selects option(s) in a <select> element identified by ref.
func (s *PageSnapshot) Select(ref string, values ...string) error {
	oid, err := s.resolveRef(ref)
	if err != nil {
		return fmt.Errorf("select %s: %w", ref, err)
	}

	valuesJSON, err := json.Marshal(values)
	if err != nil {
		return err
	}

	fn := fmt.Sprintf(`function() {
		var values = %s;
		var options = this.options;
		for (var i = 0; i < options.length; i++) {
			options[i].selected = values.indexOf(options[i].value) >= 0;
		}
		this.dispatchEvent(new Event('change', {bubbles: true}));
	}`, string(valuesJSON))

	_, err = s.callFunction(oid, fn)
	if err != nil {
		return fmt.Errorf("select %s: %w", ref, err)
	}
	return nil
}

// center returns the center coordinates of the element identified by ref.
func (s *PageSnapshot) center(ref string) (float64, float64, error) {
	oid, err := s.resolveRef(ref)
	if err != nil {
		return 0, 0, err
	}

	raw, err := s.callFunctionReturnValue(oid, `function() {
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

// callFunction calls a JS function on an element by objectID.
func (s *PageSnapshot) callFunction(objectID, fn string) (json.RawMessage, error) {
	result, err := s.tab.Call("Runtime.callFunctionOn", map[string]any{
		"functionDeclaration": fn,
		"objectId":            objectID,
	})
	if err != nil {
		return nil, err
	}
	var parsed struct {
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails,omitempty"`
	}
	if json.Unmarshal(result, &parsed) == nil && parsed.ExceptionDetails != nil {
		return nil, fmt.Errorf("js exception: %s", parsed.ExceptionDetails.Text)
	}
	return result, nil
}

// callFunctionReturnValue calls a JS function and returns the value.
func (s *PageSnapshot) callFunctionReturnValue(objectID, fn string) (json.RawMessage, error) {
	result, err := s.tab.Call("Runtime.callFunctionOn", map[string]any{
		"functionDeclaration": fn,
		"objectId":            objectID,
		"returnByValue":       true,
	})
	if err != nil {
		return nil, err
	}

	var callResult struct {
		Result struct {
			Type  string          `json:"type"`
			Value json.RawMessage `json:"value"`
		} `json:"result"`
		ExceptionDetails *struct {
			Text string `json:"text"`
		} `json:"exceptionDetails,omitempty"`
	}
	if err := json.Unmarshal(result, &callResult); err != nil {
		return nil, err
	}
	if callResult.ExceptionDetails != nil {
		return nil, fmt.Errorf("js exception: %s", callResult.ExceptionDetails.Text)
	}
	if callResult.Result.Type == "undefined" || len(callResult.Result.Value) == 0 {
		return json.RawMessage("null"), nil
	}
	return callResult.Result.Value, nil
}
