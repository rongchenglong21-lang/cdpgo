package browser

import (
	"slices"
	"testing"
)

func TestBuildArgsIncludesOperationalStabilityFlags(t *testing.T) {
	args := buildArgs(LaunchOptions{Port: 9222, StartMaximized: true, DefaultArgs: true})
	for _, want := range []string{"--hide-crash-restore-bubble", "--start-maximized"} {
		if !slices.Contains(args, want) {
			t.Fatalf("buildArgs() missing %q: %v", want, args)
		}
	}
}

func TestBuildArgsDoesNotMaximizeHeadlessChrome(t *testing.T) {
	args := buildArgs(LaunchOptions{Port: 9222, Headless: true, StartMaximized: true})
	if slices.Contains(args, "--start-maximized") {
		t.Fatalf("headless buildArgs() must not request a window state: %v", args)
	}
	if !slices.Contains(args, "--headless=new") {
		t.Fatalf("headless buildArgs() missing headless flag: %v", args)
	}
}

func TestBuildArgsCanDisableRecommendedDefaults(t *testing.T) {
	args := buildArgs(LaunchOptions{Port: 9222, DefaultArgs: false})
	if slices.Contains(args, "--disable-extensions") {
		t.Fatalf("default stability flags must be optional: %v", args)
	}
	if !slices.Contains(args, "--remote-debugging-port=9222") {
		t.Fatalf("remote debugging flag is always required: %v", args)
	}
}
