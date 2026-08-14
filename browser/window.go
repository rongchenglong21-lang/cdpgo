package browser

import (
	"encoding/json"
	"fmt"
	"time"
)

// MaximizeWindowForTarget 将 target 所在 Chrome 窗口设为最大化（Browser.setWindowBounds）。
func MaximizeWindowForTarget(b *CdpBrowser, targetID string) error {
	if b == nil || targetID == "" {
		return fmt.Errorf("maximize window: nil browser or empty target")
	}
	const attempts = 5
	var lastErr error
	for i := 0; i < attempts; i++ {
		if err := maximizeWindowOnce(b, targetID); err == nil {
			return nil
		} else {
			lastErr = err
			time.Sleep(200 * time.Millisecond)
		}
	}
	return lastErr
}

func maximizeWindowOnce(b *CdpBrowser, targetID string) error {
	raw, err := b.Session().Call("Browser.getWindowForTarget", map[string]any{
		"targetId": targetID,
	})
	if err != nil {
		return fmt.Errorf("get window for target: %w", err)
	}
	var win struct {
		WindowID int `json:"windowId"`
	}
	if err := json.Unmarshal(raw, &win); err != nil {
		return fmt.Errorf("parse window id: %w", err)
	}
	if win.WindowID == 0 {
		return fmt.Errorf("empty window id for target %q", targetID)
	}

	_, err = b.Session().Call("Browser.setWindowBounds", map[string]any{
		"windowId": win.WindowID,
		"bounds": map[string]any{
			"windowState": "maximized",
		},
	})
	if err != nil {
		return fmt.Errorf("set window bounds: %w", err)
	}
	return nil
}
