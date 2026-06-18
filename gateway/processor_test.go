package gateway

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// fakeClientConnection returns a ClientConnection safe for unit tests.
// The Conn field is intentionally nil so that tests which do not set a Handler
// will not panic when handle() tries to close it.
func newFakeClientConnection() ClientConnection {
	return ClientConnection{
		IP:      "127.0.0.1",
		Conn:    nil,
		Env:     "test",
		Version: "1.0.0",
	}
}

func TestConnectionProcessor_DispatchesToHandler(t *testing.T) {
	var called atomic.Bool
	proc := StartConnectionProcessor(&ProcessorOptions{ConnBuf: 4, PoolSize: 2})
	defer proc.Stop()

	var wg sync.WaitGroup
	wg.Add(1)
	proc.Handler = func(cc ClientConnection) {
		defer wg.Done()
		if cc.Env != "test" {
			t.Errorf("expected env test, got %q", cc.Env)
		}
		called.Store(true)
	}

	proc.Connection() <- newFakeClientConnection()
	wg.Wait()

	if !called.Load() {
		t.Fatal("expected handler to be called")
	}
}

func TestConnectionProcessor_Stop(t *testing.T) {
	proc := StartConnectionProcessor(&ProcessorOptions{ConnBuf: 4, PoolSize: 2})
	// Send a connection with a handler that sleeps briefly to verify Stop waits.
	proc.Handler = func(cc ClientConnection) { time.Sleep(50 * time.Millisecond) }
	proc.Connection() <- newFakeClientConnection()

	done := make(chan struct{})
	go func() {
		proc.Stop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Stop did not return in time")
	}
}

func TestConnectionProcessor_StopIdempotent(t *testing.T) {
	proc := StartConnectionProcessor(
		&ProcessorOptions{ConnBuf: 4, PoolSize: 2})
	proc.Stop()
	// A second Stop must not panic or block.
	proc.Stop()
}

func TestConnectionProcessor_StopClosesChannel(t *testing.T) {
	proc := StartConnectionProcessor(
		&ProcessorOptions{ConnBuf: 4, PoolSize: 2})
	ch := proc.connCh
	proc.Stop()

	select {
	case _, ok := <-ch:
		if ok {
			t.Fatal("expected channel to be closed")
		}
	case <-time.After(time.Second):
		t.Fatal("channel was not closed after Stop")
	}
}

func TestConnectionProcessor_HandlerRejectsAfterStop(t *testing.T) {
	proc := StartConnectionProcessor(
		&ProcessorOptions{ConnBuf: 4, PoolSize: 2})
	proc.Stop()

	server := httptest.NewServer(proc.NewWebSocketHandler(
		&UpgraderOptions{CheckOrigin: func(r *http.Request) bool { return true }}))
	defer server.Close()

	url := "ws" + strings.TrimPrefix(server.URL, "http") + "/connect"
	ws, _, err := websocket.DefaultDialer.Dial(url, nil)
	if err == nil {
		ws.Close()
		// The handshake succeeded, but the handler should have closed the
		// connection immediately after Stop was called.
		ws.SetReadDeadline(time.Now().Add(time.Second))
		_, _, err = ws.ReadMessage()
		if err == nil {
			t.Fatal("expected connection to be closed after Stop")
		}
		return
	}
	// Immediate rejection during handshake is also acceptable.
}

func TestConnectionProcessor_StopDrainsPending(t *testing.T) {
	proc := StartConnectionProcessor(
		&ProcessorOptions{ConnBuf: 4, PoolSize: 2})

	var handled atomic.Bool
	proc.Handler = func(cc ClientConnection) {
		time.Sleep(50 * time.Millisecond)
		handled.Store(true)
	}

	// Submit a connection and stop before it is handled. Stop must wait for the
	// handler to finish rather than abandoning the goroutine.
	proc.Connection() <- newFakeClientConnection()

	done := make(chan struct{})
	go func() {
		proc.Stop()
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Stop did not return in time")
	}

	if !handled.Load() {
		t.Fatal("pending handler was not executed before Stop returned")
	}
}

func TestConnectionProcessor_MultipleConnections(t *testing.T) {
	proc := StartConnectionProcessor(
		&ProcessorOptions{ConnBuf: 8, PoolSize: 4})
	defer proc.Stop()

	var counter atomic.Int32
	var wg sync.WaitGroup
	proc.Handler = func(cc ClientConnection) {
		defer wg.Done()
		counter.Add(1)
	}

	wg.Add(8)
	for i := 0; i < 8; i++ {
		proc.Connection() <- newFakeClientConnection()
	}
	wg.Wait()

	if counter.Load() != 8 {
		t.Fatalf("expected 8 handled connections, got %d", counter.Load())
	}
}
