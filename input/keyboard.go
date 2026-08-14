package input

import (
	"time"

	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// Key name to CDP key descriptor mapping.
var keyDefinitions = map[string]keyDef{
	"Enter":      {key: "Enter", code: "Enter", keyCode: 13},
	"Tab":        {key: "Tab", code: "Tab", keyCode: 9},
	"Escape":     {key: "Escape", code: "Escape", keyCode: 27},
	"Backspace":  {key: "Backspace", code: "Backspace", keyCode: 8},
	"Delete":     {key: "Delete", code: "Delete", keyCode: 46},
	"ArrowUp":    {key: "ArrowUp", code: "ArrowUp", keyCode: 38},
	"ArrowDown":  {key: "ArrowDown", code: "ArrowDown", keyCode: 40},
	"ArrowLeft":  {key: "ArrowLeft", code: "ArrowLeft", keyCode: 37},
	"ArrowRight": {key: "ArrowRight", code: "ArrowRight", keyCode: 39},
	"Home":       {key: "Home", code: "Home", keyCode: 36},
	"End":        {key: "End", code: "End", keyCode: 35},
	"PageUp":     {key: "PageUp", code: "PageUp", keyCode: 33},
	"PageDown":   {key: "PageDown", code: "PageDown", keyCode: 34},
	"Space":      {key: " ", code: "Space", keyCode: 32},
}

type keyDef struct {
	key     string
	code    string
	keyCode int
}

// Type types text character by character with keyDown/char/keyUp events.
func Type(t *tab.CdpTab, text string, opts ...TypeOption) error {
	o := defaultTypeOptions()
	for _, fn := range opts {
		fn(o)
	}

	for _, ch := range text {
		s := string(ch)

		// keyDown (no text — text on keyDown causes a duplicate character)
		if _, err := t.Call("Input.dispatchKeyEvent", map[string]any{
			"type": "keyDown",
			"key":  s,
		}); err != nil {
			return err
		}

		// char (carries the actual text input)
		if _, err := t.Call("Input.dispatchKeyEvent", map[string]any{
			"type": "char",
			"text": s,
		}); err != nil {
			return err
		}

		// keyUp
		if _, err := t.Call("Input.dispatchKeyEvent", map[string]any{
			"type": "keyUp",
			"key":  s,
		}); err != nil {
			return err
		}

		if o.delay > 0 {
			time.Sleep(o.delay)
		}
	}
	return nil
}

// Press presses and releases a key (e.g., "Enter", "Tab", "Escape").
func Press(t *tab.CdpTab, key string, opts ...KeyOption) error {
	if err := KeyDown(t, key, opts...); err != nil {
		return err
	}
	return KeyUp(t, key, opts...)
}

// KeyDown dispatches a keyDown event.
func KeyDown(t *tab.CdpTab, key string, opts ...KeyOption) error {
	o := defaultKeyOptions()
	for _, fn := range opts {
		fn(o)
	}

	params := buildKeyEventParams("keyDown", key, o)
	_, err := t.Call("Input.dispatchKeyEvent", params)
	return err
}

// KeyUp dispatches a keyUp event.
func KeyUp(t *tab.CdpTab, key string, opts ...KeyOption) error {
	o := defaultKeyOptions()
	for _, fn := range opts {
		fn(o)
	}

	params := buildKeyEventParams("keyUp", key, o)
	_, err := t.Call("Input.dispatchKeyEvent", params)
	return err
}

func buildKeyEventParams(eventType, key string, o *keyOptions) map[string]any {
	params := map[string]any{
		"type": eventType,
	}

	if def, ok := keyDefinitions[key]; ok {
		params["key"] = def.key
		params["code"] = def.code
		params["windowsVirtualKeyCode"] = def.keyCode
		params["nativeVirtualKeyCode"] = def.keyCode
	} else {
		// For single character keys, only set text on keyDown (not keyUp).
		params["key"] = key
		if eventType == "keyDown" {
			params["text"] = key
		}
	}

	if o.modifiers != 0 {
		params["modifiers"] = o.modifiers
	}
	return params
}
