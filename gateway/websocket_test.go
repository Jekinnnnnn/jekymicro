package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

func TestNewWebSocketHandler_DeliversClientConnection(t *testing.T) {
	connCh := make(chan ClientConnection, 2)
	upgrader := &UpgraderOptions{
		HandshakeTimeout: time.Second,
		WriteBufferSize:  256,
		ReadBufferSize:   32,
	}

	handler := NewWebSocketHandler(upgrader, connCh)
	server := httptest.NewServer(handler)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connect?version=1.2.3&env=test"
	ws, resp, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		if resp != nil {
			t.Fatalf("dial failed: %v (status %d)", err, resp.StatusCode)
		}
		t.Fatalf("dial failed: %v", err)
	}
	defer ws.Close()

	select {
	case cc := <-connCh:
		if cc.Conn == nil {
			t.Fatal("expected websocket connection")
		}
		if cc.Version != "1.2.3" {
			t.Fatalf("expected version 1.2.3, got %q", cc.Version)
		}
		if cc.Env != "test" {
			t.Fatalf("expected env test, got %q", cc.Env)
		}
		if cc.IP == "" {
			t.Fatal("expected non-empty IP")
		}
		cc.Conn.Close()
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for ClientConnection")
	}
}

func TestNewWebSocketHandler_ChannelFull(t *testing.T) {
	connCh := make(chan ClientConnection, 0)
	upgrader := &UpgraderOptions{}

	handler := NewWebSocketHandler(upgrader, connCh)
	server := httptest.NewServer(handler)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connect"
	ws, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		// Immediate handshake rejection is also acceptable.
		return
	}
	defer ws.Close()

	// The server accepted the handshake and then closed the connection
	// because the channel was full. Verify no ClientConnection was delivered.
	select {
	case <-connCh:
		t.Fatal("did not expect ClientConnection when channel full")
	case <-time.After(200 * time.Millisecond):
	}

	// Read should fail quickly because the server closed the connection.
	ws.SetReadDeadline(time.Now().Add(time.Second))
	_, _, err = ws.ReadMessage()
	if err == nil {
		t.Fatal("expected connection to be closed after channel-full rejection")
	}
}

func TestNewWebSocketHandler_CustomCheckOrigin(t *testing.T) {
	connCh := make(chan ClientConnection, 1)
	upgrader := &UpgraderOptions{
		CheckOrigin: func(r *http.Request) bool { return false },
	}

	handler := NewWebSocketHandler(upgrader, connCh)
	server := httptest.NewServer(handler)
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connect"
	ws, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err == nil {
		ws.Close()
		t.Fatal("expected dial rejection due to CheckOrigin")
	}
}
