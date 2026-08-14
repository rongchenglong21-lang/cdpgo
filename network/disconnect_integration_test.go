package network_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gorilla/websocket"
	"github.com/rongchenglong21-lang/cdpgo/browser"
	"github.com/rongchenglong21-lang/cdpgo/match"
	"github.com/rongchenglong21-lang/cdpgo/network"
	"github.com/rongchenglong21-lang/cdpgo/tab"
)

func TestTabAndWebSocketDisconnectCloseListenersQuickly(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	connected := make(chan *websocket.Conn, 1)
	var writeMu sync.Mutex
	mux := http.NewServeMux()
	server := httptest.NewServer(mux)
	defer server.Close()

	wsURL := "ws" + strings.TrimPrefix(server.URL, "http") + "/devtools/browser/test"
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": wsURL})
	})
	mux.HandleFunc("/devtools/browser/test", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		connected <- conn
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var request struct {
				ID int64 `json:"id"`
			}
			if json.Unmarshal(payload, &request) == nil {
				writeMu.Lock()
				_ = conn.WriteJSON(map[string]any{"id": request.ID, "result": map[string]any{}})
				writeMu.Unlock()
			}
		}
	})

	br, err := browser.Attach(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer br.Close()
	cdpTab, err := tab.NewFromAttached(br, "target-1", "session-1")
	if err != nil {
		t.Fatal(err)
	}
	tabListener, err := network.Listen(cdpTab, match.Prefix("/"))
	if err != nil {
		t.Fatal(err)
	}
	serverConn := <-connected
	writeMu.Lock()
	if err := serverConn.WriteJSON(map[string]any{
		"method": "Target.detachedFromTarget",
		"params": map[string]any{"sessionId": "session-1"},
	}); err != nil {
		writeMu.Unlock()
		t.Fatal(err)
	}
	writeMu.Unlock()
	select {
	case <-tabListener.Done():
		if tabListener.Err() == nil || !strings.Contains(tabListener.Err().Error(), "-32001") {
			t.Fatalf("unexpected tab listener error: %v", tabListener.Err())
		}
	case <-time.After(2 * time.Second):
		t.Fatal("listener remained blocked after tab detach")
	}

	listener, err := network.Listen(cdpTab, match.Prefix("/"))
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Stop()
	start := time.Now()
	writeMu.Lock()
	if err := serverConn.Close(); err != nil {
		writeMu.Unlock()
		t.Fatal(err)
	}
	writeMu.Unlock()
	select {
	case <-listener.Done():
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Fatalf("disconnect propagation took %s", elapsed)
		}
		if listener.Err() == nil {
			t.Fatal("listener must retain websocket disconnect error")
		}
	case <-time.After(2 * time.Second):
		t.Fatal("listener remained blocked after websocket disconnect")
	}
}
