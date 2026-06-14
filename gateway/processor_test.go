package gateway

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/gorilla/websocket"
)

// fakeWSConn is a tiny stub satisfying only what NewWebSocketHandler sends.
// We use a real *websocket.Conn only for type compatibility; for these tests
// the connection is never read or written.
func newFakeClientConnection() ClientConnection {
	return ClientConnection{
		IP:      "127.0.0.1",
		Conn:    &websocket.Conn{},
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

func TestConnectionProcessor_MultipleConnections(t *testing.T) {
	proc := StartConnectionProcessor(
		&ProcessorOptions{ConnBuf: 8, PoolSize: 4})
	defer proc.Stop()

	var counter atomic.Int32
	proc.Handler = func(cc ClientConnection) {
		counter.Add(1)
	}

	for i := 0; i < 8; i++ {
		proc.Connection() <- newFakeClientConnection()
	}

	// Give the pool time to drain.
	for i := 0; i < 100 && counter.Load() < 8; i++ {
		time.Sleep(10 * time.Millisecond)
	}

	if counter.Load() != 8 {
		t.Fatalf("expected 8 handled connections, got %d", counter.Load())
	}
}
