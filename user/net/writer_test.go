package net

import (
	"context"
	"net"
	"runtime"
	"sync"
	"testing"
	"time"

	"github.com/jekymicro/jekymicro/protocol"
)

// mockConn implements net.Conn for testing.
type mockConn struct {
	mu       sync.Mutex
	writeBuf []byte
	closed   bool
}

func (m *mockConn) Read(b []byte) (int, error)  { return 0, nil }
func (m *mockConn) Write(b []byte) (int, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.writeBuf = append(m.writeBuf, b...)
	return len(b), nil
}
func (m *mockConn) Close() error                { m.mu.Lock(); m.closed = true; m.mu.Unlock(); return nil }
func (m *mockConn) LocalAddr() net.Addr         { return nil }
func (m *mockConn) RemoteAddr() net.Addr        { return nil }
func (m *mockConn) SetDeadline(t time.Time) error      { return nil }
func (m *mockConn) SetReadDeadline(t time.Time) error  { return nil }
func (m *mockConn) SetWriteDeadline(t time.Time) error { return nil }

func (m *mockConn) writtenData() []byte {
	m.mu.Lock()
	defer m.mu.Unlock()
	buf := make([]byte, len(m.writeBuf))
	copy(buf, m.writeBuf)
	return buf
}

func TestWriteWorker_BasicSend(t *testing.T) {
	list := InitAllWriteWorker()
	defer list.StopAll()

	conn := &mockConn{}
	base := &protocol.Base{MsgId: 1001, Seq: 1, Buffer: []byte("hello")}

	w := list.GetWorker("user-1")
	if err := w.Send(context.Background(), conn, base); err != nil {
		t.Fatal(err)
	}

	written := conn.writtenData()
	if len(written) == 0 {
		t.Fatal("expected data to be written to conn")
	}

	decoded, err := protocol.Unmarshal(written)
	if err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}
	if !decoded.Equals(base) {
		t.Fatalf("decoded mismatch: got %+v, want %+v", decoded, base)
	}
}

func TestWriteWorker_HashConsistency(t *testing.T) {
	list := InitAllWriteWorker()
	defer list.StopAll()

	w1 := list.GetWorker("alice")
	w2 := list.GetWorker("alice")
	w3 := list.GetWorker("bob")

	if w1 != w2 {
		t.Fatal("same userID must map to the same worker")
	}
	// Bob might map to the same worker by chance, but with 2+ workers
	// the probability is low. We just verify it doesn't panic.
	_ = w3
}

func TestWriteWorker_StopAll(t *testing.T) {
	list := InitAllWriteWorker()
	list.StopAll()

	// After StopAll, Send should return an error and not panic.
	conn := &mockConn{}
	w := list.GetWorker("user-1")
	if err := w.Send(context.Background(), conn, &protocol.Base{MsgId: 1}); err == nil {
		t.Fatal("expected error after StopAll")
	}
}

func TestWriteWorker_MultipleMessagesOrdered(t *testing.T) {
	list := InitAllWriteWorker()
	defer list.StopAll()

	conn := &mockConn{}
	w := list.GetWorker("ordered-user")

	const n = 10
	for i := 0; i < n; i++ {
		if err := w.Send(context.Background(), conn, &protocol.Base{MsgId: uint32(i), Seq: uint64(i)}); err != nil {
			t.Fatal(err)
		}
	}

	// Wait until all messages have been written.
	var written []byte
	for i := 0; i < 1000; i++ {
		written = conn.writtenData()
		packets, remaining, err := protocol.SplitPackets(written)
		if err == nil && len(remaining) == 0 && len(packets) == n {
			written = written[:len(written)-len(remaining)]
			break
		}
		runtime.Gosched()
	}

	packets, remaining, err := protocol.SplitPackets(written)
	if err != nil {
		t.Fatalf("split packets failed: %v", err)
	}
	if len(remaining) != 0 {
		t.Fatalf("expected 0 remaining bytes, got %d", len(remaining))
	}
	if len(packets) != n {
		t.Fatalf("expected %d packets, got %d", n, len(packets))
	}
	for i, p := range packets {
		if p.MsgId != uint32(i) {
			t.Fatalf("packet %d: expected MsgId %d, got %d", i, i, p.MsgId)
		}
	}
}
