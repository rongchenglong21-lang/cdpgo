package page

import (
	"testing"
	"time"
)

func TestScreenshotValidatesOptionsBeforeCallingCDP(t *testing.T) {
	if _, err := Screenshot(nil, WithFormat("gif")); err == nil {
		t.Fatal("unsupported format must be rejected")
	}
	if _, err := Screenshot(nil, WithClip(Clip{Width: 0, Height: 10})); err == nil {
		t.Fatal("empty clip must be rejected")
	}
}

func TestWaitForValidatesArguments(t *testing.T) {
	if _, err := WaitFor(nil, "#ready"); err == nil {
		t.Fatal("nil tab must be rejected")
	}
	if _, err := WaitFor(nil, "", WithPollInterval(-time.Second)); err == nil {
		t.Fatal("invalid wait arguments must be rejected")
	}
}
