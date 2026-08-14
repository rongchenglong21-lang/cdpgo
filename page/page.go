package page

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/rongchenglong21-lang/cdpgo/js"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

// Title returns the page title.
func Title(t *tab.CdpTab) (string, error) {
	return js.EvalAs[string](t, "document.title")
}

// URL returns the current page URL.
func URL(t *tab.CdpTab) (string, error) {
	return js.EvalAs[string](t, "window.location.href")
}

// HTML returns the page's full HTML source.
func HTML(t *tab.CdpTab) (string, error) {
	return js.EvalAs[string](t, "document.documentElement.outerHTML")
}

// Text returns the page's visible text content.
func Text(t *tab.CdpTab) (string, error) {
	return js.EvalAs[string](t, "document.body.innerText")
}

// Screenshot captures a page screenshot and returns PNG (or JPEG) data.
func Screenshot(t *tab.CdpTab, opts ...ScreenshotOption) ([]byte, error) {
	o := defaultScreenshotOptions()
	for _, fn := range opts {
		fn(o)
	}
	o.format = strings.ToLower(o.format)
	if o.format != "png" && o.format != "jpeg" {
		return nil, fmt.Errorf("capture screenshot: format must be png or jpeg")
	}
	if o.format == "jpeg" && (o.quality < 0 || o.quality > 100) {
		return nil, fmt.Errorf("capture screenshot: JPEG quality must be between 0 and 100")
	}
	if o.clip != nil && (o.clip.Width <= 0 || o.clip.Height <= 0) {
		return nil, fmt.Errorf("capture screenshot: clip width and height must be positive")
	}

	params := map[string]any{
		"format": o.format,
	}
	if o.format == "jpeg" {
		params["quality"] = o.quality
	}
	if o.clip != nil {
		scale := o.clip.Scale
		if scale <= 0 {
			scale = 1
		}
		params["clip"] = map[string]any{
			"x":      o.clip.X,
			"y":      o.clip.Y,
			"width":  o.clip.Width,
			"height": o.clip.Height,
			"scale":  scale,
		}
		params["captureBeyondViewport"] = true
	}

	result, err := t.Call("Page.captureScreenshot", params)
	if err != nil {
		return nil, fmt.Errorf("capture screenshot: %w", err)
	}

	var screenshotResult struct {
		Data string `json:"data"`
	}
	if err := json.Unmarshal(result, &screenshotResult); err != nil {
		return nil, err
	}

	return base64.StdEncoding.DecodeString(screenshotResult.Data)
}
