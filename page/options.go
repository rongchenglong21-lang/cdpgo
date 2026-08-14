package page

import "time"

const (
	defaultWaitTimeout  = 30 * time.Second
	defaultPollInterval = 100 * time.Millisecond
)

type waitOptions struct {
	timeout      time.Duration
	pollInterval time.Duration
}

// WaitOption configures WaitFor behavior.
type WaitOption func(*waitOptions)

// WithWaitTimeout sets the timeout for waiting operations.
func WithWaitTimeout(d time.Duration) WaitOption {
	return func(o *waitOptions) { o.timeout = d }
}

// WithPollInterval sets the polling interval for waiting operations.
func WithPollInterval(d time.Duration) WaitOption {
	return func(o *waitOptions) { o.pollInterval = d }
}

func defaultWaitOptions() *waitOptions {
	return &waitOptions{
		timeout:      defaultWaitTimeout,
		pollInterval: defaultPollInterval,
	}
}

// Clip describes a CSS-pixel region for Page.captureScreenshot.
type Clip struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
	Scale  float64 // 0 ⇒ 1
}

type screenshotOptions struct {
	format  string
	quality int
	clip    *Clip
}

// ScreenshotOption configures screenshot behavior.
type ScreenshotOption func(*screenshotOptions)

// WithFormat sets the screenshot format ("png" or "jpeg").
func WithFormat(format string) ScreenshotOption {
	return func(o *screenshotOptions) { o.format = format }
}

// WithQuality sets the JPEG quality (0-100).
func WithQuality(quality int) ScreenshotOption {
	return func(o *screenshotOptions) { o.quality = quality }
}

// WithClip limits the screenshot to a CSS-pixel rectangle.
func WithClip(c Clip) ScreenshotOption {
	return func(o *screenshotOptions) {
		cp := c
		o.clip = &cp
	}
}

func defaultScreenshotOptions() *screenshotOptions {
	return &screenshotOptions{
		format:  "png",
		quality: 80,
	}
}
