package network

import (
	"errors"
	"sync"
	"testing"
)

// TestListenerDoneCascade 验证 Stop 关闭 C 通道（模拟 session 断连级联）。
func TestListenerDoneCascade(t *testing.T) {
	l := &CdpListener{
		ch:   make(chan Intercepted, 1),
		done: make(chan struct{}),
	}
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		for range l.C() {
		}
	}()
	l.Stop()
	wg.Wait()
}

func TestListenerPropagatesDisconnectError(t *testing.T) {
	want := errors.New("-32001 Session not found")
	l := &CdpListener{
		ch:   make(chan Intercepted),
		done: make(chan struct{}),
		err:  want,
	}
	l.Stop()
	if !errors.Is(l.Err(), want) {
		t.Fatalf("Err()=%v", l.Err())
	}
	select {
	case <-l.Done():
	default:
		t.Fatal("Done must close")
	}
}
