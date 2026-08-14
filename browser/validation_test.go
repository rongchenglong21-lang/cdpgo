package browser

import "testing"

func TestAttachRejectsInvalidDebugURL(t *testing.T) {
	if _, err := Attach("not-a-url"); err == nil {
		t.Fatal("Attach must reject an invalid debug URL")
	}
}

func TestLaunchRejectsInvalidPortBeforeStartingChrome(t *testing.T) {
	for _, port := range []int{0, -1, 65536} {
		if _, err := Launch(WithPort(port)); err == nil {
			t.Fatalf("Launch must reject port %d", port)
		}
	}
}
