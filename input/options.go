package input

import "time"

type mouseOptions struct {
	button     string
	clickCount int
}

// MouseOption configures mouse operations.
type MouseOption func(*mouseOptions)

// WithButton sets the mouse button ("left", "middle", "right").
func WithButton(button string) MouseOption {
	return func(o *mouseOptions) { o.button = button }
}

func defaultMouseOptions() *mouseOptions {
	return &mouseOptions{
		button:     "left",
		clickCount: 1,
	}
}

type keyOptions struct {
	modifiers int
}

// KeyOption configures keyboard operations.
type KeyOption func(*keyOptions)

// WithModifiers sets modifier keys (1=Alt, 2=Ctrl, 4=Meta, 8=Shift).
func WithModifiers(modifiers int) KeyOption {
	return func(o *keyOptions) { o.modifiers = modifiers }
}

func defaultKeyOptions() *keyOptions {
	return &keyOptions{}
}

type typeOptions struct {
	delay time.Duration
}

// TypeOption configures typing behavior.
type TypeOption func(*typeOptions)

// WithTypeDelay sets the delay between each character when typing.
func WithTypeDelay(d time.Duration) TypeOption {
	return func(o *typeOptions) { o.delay = d }
}

func defaultTypeOptions() *typeOptions {
	return &typeOptions{
		delay: 0,
	}
}
