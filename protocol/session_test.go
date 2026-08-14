package protocol

import (
	"errors"
	"testing"
)

func TestSessionRetainsDisconnectError(t *testing.T) {
	want := errors.New("websocket EOF")
	session := &CdpSession{}
	session.setErr(want)
	if !errors.Is(session.Err(), want) {
		t.Fatalf("Err()=%v", session.Err())
	}
	// Preserve the first/root disconnect cause.
	session.setErr(errors.New("later error"))
	if !errors.Is(session.Err(), want) {
		t.Fatalf("first error was overwritten: %v", session.Err())
	}
}
