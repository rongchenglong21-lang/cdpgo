package network_test

import (
	"context"
	"encoding/json"
	"fmt"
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
)

type fakeCDPRequest struct {
	ID        int64           `json:"id"`
	Method    string          `json:"method"`
	Params    json.RawMessage `json:"params"`
	SessionID string          `json:"sessionId"`
}

type fakeCDPServer struct {
	server   *httptest.Server
	commands []string
	mu       sync.Mutex
	writeMu  sync.Mutex
	handler  func(*fakeCDPServer, *websocket.Conn, fakeCDPRequest)
}

func newFakeCDPServer(t *testing.T, handler func(*fakeCDPServer, *websocket.Conn, fakeCDPRequest)) *fakeCDPServer {
	t.Helper()
	fake := &fakeCDPServer{handler: handler}
	upgrader := websocket.Upgrader{CheckOrigin: func(*http.Request) bool { return true }}
	mux := http.NewServeMux()
	fake.server = httptest.NewServer(mux)
	wsURL := "ws" + strings.TrimPrefix(fake.server.URL, "http") + "/devtools/browser/test"
	mux.HandleFunc("/json/version", func(w http.ResponseWriter, _ *http.Request) {
		_ = json.NewEncoder(w).Encode(map[string]string{"webSocketDebuggerUrl": wsURL})
	})
	mux.HandleFunc("/devtools/browser/test", func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		for {
			_, payload, err := conn.ReadMessage()
			if err != nil {
				return
			}
			var req fakeCDPRequest
			if json.Unmarshal(payload, &req) != nil {
				continue
			}
			fake.handler(fake, conn, req)
		}
	})
	return fake
}

func (f *fakeCDPServer) close() { f.server.Close() }

func (f *fakeCDPServer) record(command string) {
	f.mu.Lock()
	f.commands = append(f.commands, command)
	f.mu.Unlock()
}

func (f *fakeCDPServer) index(command string) int {
	f.mu.Lock()
	defer f.mu.Unlock()
	for i, current := range f.commands {
		if current == command {
			return i
		}
	}
	return -1
}

func (f *fakeCDPServer) write(conn *websocket.Conn, value any) {
	f.writeMu.Lock()
	defer f.writeMu.Unlock()
	_ = conn.WriteJSON(value)
}

func (f *fakeCDPServer) respond(conn *websocket.Conn, req fakeCDPRequest, result any) {
	response := map[string]any{"id": req.ID, "result": result}
	if req.SessionID != "" {
		response["sessionId"] = req.SessionID
	}
	f.write(conn, response)
}

func (f *fakeCDPServer) emitFirstResponse(conn *websocket.Conn, sessionID string) {
	events := []map[string]any{
		{
			"method": "Network.requestWillBeSent", "sessionId": sessionID,
			"params": map[string]any{
				"requestId": "request-1",
				"request": map[string]any{
					"url": "https://example.test/api/first", "method": "GET",
					"headers": map[string]string{}, "postData": "",
				},
			},
		},
		{
			"method": "Network.responseReceived", "sessionId": sessionID,
			"params": map[string]any{
				"requestId": "request-1",
				"response": map[string]any{
					"url": "https://example.test/api/first", "status": 200,
					"headers":  map[string]string{"Content-Type": "application/json"},
					"mimeType": "application/json",
				},
			},
		},
		{
			"method": "Network.loadingFinished", "sessionId": sessionID,
			"params": map[string]any{"requestId": "request-1"},
		},
	}
	for _, event := range events {
		f.write(conn, event)
	}
}

func commonTargetCommand(fake *fakeCDPServer, conn *websocket.Conn, req fakeCDPRequest) bool {
	switch req.Method {
	case "Target.createTarget":
		fake.respond(conn, req, map[string]any{"targetId": "target-1"})
	case "Target.attachToTarget":
		fake.respond(conn, req, map[string]any{"sessionId": "session-1"})
	case "Runtime.enable", "Target.closeTarget":
		fake.respond(conn, req, map[string]any{})
	case "Network.getResponseBody":
		fake.respond(conn, req, map[string]any{"body": `{"first":true}`, "base64Encoded": false})
	default:
		return false
	}
	return true
}

func TestOpenAndListenEnablesNetworkBeforeInitialNavigation(t *testing.T) {
	fake := newFakeCDPServer(t, func(fake *fakeCDPServer, conn *websocket.Conn, req fakeCDPRequest) {
		fake.record(req.Method)
		if commonTargetCommand(fake, conn, req) {
			return
		}
		switch req.Method {
		case "Network.enable":
			fake.respond(conn, req, map[string]any{})
		case "Page.navigate":
			fake.respond(conn, req, map[string]any{"frameId": "frame-1", "loaderId": "loader-1"})
			fake.emitFirstResponse(conn, "session-1")
		default:
			fake.respond(conn, req, map[string]any{})
		}
	})
	defer fake.close()

	b, err := browser.Attach(fake.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()

	capture, err := network.OpenAndListen(b, "https://example.test", match.Prefix("/api/"))
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()

	select {
	case item := <-capture.C():
		if got := string(item.Response.Body); got != `{"first":true}` {
			t.Fatalf("body=%q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("initial navigation response was missed")
	}

	networkIndex := fake.index("Network.enable")
	navigateIndex := fake.index("Page.navigate")
	if networkIndex < 0 || navigateIndex < 0 || networkIndex >= navigateIndex {
		t.Fatalf("command order=%v; Network.enable must precede Page.navigate", fake.commands)
	}
}

func TestCapturePopupInstallsListenerBeforeResume(t *testing.T) {
	var triggerRequest *fakeCDPRequest
	fake := newFakeCDPServer(t, func(fake *fakeCDPServer, conn *websocket.Conn, req fakeCDPRequest) {
		commandName := req.Method
		if req.Method == "Target.setAutoAttach" {
			var params struct {
				AutoAttach             bool `json:"autoAttach"`
				WaitForDebuggerOnStart bool `json:"waitForDebuggerOnStart"`
			}
			_ = json.Unmarshal(req.Params, &params)
			commandName = fmt.Sprintf("Target.setAutoAttach:%t:%t", params.AutoAttach, params.WaitForDebuggerOnStart)
		}
		fake.record(commandName)

		if commonTargetCommand(fake, conn, req) {
			return
		}
		switch req.Method {
		case "Target.setAutoAttach":
			fake.respond(conn, req, map[string]any{})
		case "Test.triggerPopup":
			copyReq := req
			triggerRequest = &copyReq
			fake.write(conn, map[string]any{
				"method": "Target.attachedToTarget",
				"params": map[string]any{
					"sessionId": "popup-session",
					"targetInfo": map[string]any{
						"targetId": "popup-target", "type": "page", "url": "",
					},
					"waitingForDebugger": true,
				},
			})
		case "Network.enable":
			fake.respond(conn, req, map[string]any{})
		case "Runtime.runIfWaitingForDebugger":
			fake.respond(conn, req, map[string]any{})
			if triggerRequest != nil {
				fake.respond(conn, *triggerRequest, map[string]any{})
			}
			fake.emitFirstResponse(conn, "popup-session")
		default:
			fake.respond(conn, req, map[string]any{})
		}
	})
	defer fake.close()

	b, err := browser.Attach(fake.server.URL)
	if err != nil {
		t.Fatal(err)
	}
	defer b.Close()

	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	capture, err := network.CapturePopup(ctx, b, match.Prefix("/api/"), func() error {
		_, err := b.Session().Call("Test.triggerPopup", nil)
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	defer capture.Close()

	select {
	case item := <-capture.C():
		if got := string(item.Response.Body); got != `{"first":true}` {
			t.Fatalf("body=%q", got)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("popup first response was missed")
	}

	networkIndex := fake.index("Network.enable")
	stopFreezingIndex := fake.index("Target.setAutoAttach:true:false")
	resumeIndex := fake.index("Runtime.runIfWaitingForDebugger")
	if networkIndex < 0 || stopFreezingIndex < 0 || resumeIndex < 0 ||
		networkIndex >= stopFreezingIndex || stopFreezingIndex >= resumeIndex {
		t.Fatalf("command order=%v", fake.commands)
	}
}
