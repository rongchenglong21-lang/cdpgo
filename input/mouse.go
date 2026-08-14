package input

import (
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// Click performs a mouse click at the given coordinates.
func Click(t *tab.CdpTab, x, y float64, opts ...MouseOption) error {
	o := defaultMouseOptions()
	for _, fn := range opts {
		fn(o)
	}

	// Move to target first so Chrome dispatches to the correct element.
	if err := Move(t, x, y); err != nil {
		return err
	}

	// mousePressed
	if _, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mousePressed",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": o.clickCount,
	}); err != nil {
		return err
	}

	// mouseReleased
	_, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mouseReleased",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": o.clickCount,
	})
	return err
}

// DoubleClick performs a double-click at the given coordinates.
func DoubleClick(t *tab.CdpTab, x, y float64, opts ...MouseOption) error {
	o := defaultMouseOptions()
	for _, fn := range opts {
		fn(o)
	}

	// Move to target first.
	if err := Move(t, x, y); err != nil {
		return err
	}

	// First click (clickCount=1)
	if _, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mousePressed",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": 1,
	}); err != nil {
		return err
	}
	if _, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mouseReleased",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": 1,
	}); err != nil {
		return err
	}

	// Second click (clickCount=2)
	if _, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mousePressed",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": 2,
	}); err != nil {
		return err
	}
	_, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mouseReleased",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": 2,
	})
	return err
}

// Move moves the mouse to the given coordinates.
func Move(t *tab.CdpTab, x, y float64) error {
	_, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type": "mouseMoved",
		"x":    x,
		"y":    y,
	})
	return err
}

// MouseDown presses the primary mouse button at (x, y) without releasing.
func MouseDown(t *tab.CdpTab, x, y float64, opts ...MouseOption) error {
	o := defaultMouseOptions()
	for _, fn := range opts {
		fn(o)
	}
	_, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mousePressed",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": o.clickCount,
	})
	return err
}

// MouseUp releases the primary mouse button at (x, y).
func MouseUp(t *tab.CdpTab, x, y float64, opts ...MouseOption) error {
	o := defaultMouseOptions()
	for _, fn := range opts {
		fn(o)
	}
	_, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":       "mouseReleased",
		"x":          x,
		"y":          y,
		"button":     o.button,
		"clickCount": o.clickCount,
	})
	return err
}

// Scroll performs a mouse wheel scroll at the given coordinates.
func Scroll(t *tab.CdpTab, x, y, deltaX, deltaY float64) error {
	_, err := t.Call("Input.dispatchMouseEvent", map[string]any{
		"type":   "mouseWheel",
		"x":      x,
		"y":      y,
		"deltaX": deltaX,
		"deltaY": deltaY,
	})
	return err
}
