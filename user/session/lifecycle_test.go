package session

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/internal/testutil"
	usernet "github.com/jekymicro/jekymicro/user/net"
	"go.uber.org/zap"
)

func newTestSession(conn net.Conn) *DefaultSession {
	s := New(conn)
	s.BindWorker(usernet.NewWriteWorkerList(usernet.DefaultConfig()).GetWorker(""))
	return s
}

func TestSessionLifecycle_StartStop(t *testing.T) {
	conn := testutil.NewMockConn()
	s := newTestSession(conn)
	lc := &SessionLifecycle{Logger: zap.NewNop()}
	s.SetLifecycle(lc)

	if err := lc.Start(context.Background(), s); err != nil {
		t.Fatal(err)
	}
	if s.state.Status() != StatusInit {
		t.Fatalf("expected Init, got %v", s.state.Status())
	}
	// Simulate registration transition.
	if _, ok := s.State().Transition(StatusInit, StatusListening); !ok {
		t.Fatal("expected transition to Listening")
	}
	if err := lc.Stop(s); err != nil {
		t.Fatal(err)
	}
	if s.state.Status() != StatusClosing {
		t.Fatalf("expected Closing, got %v", s.state.Status())
	}
}

func TestSessionLifecycle_StopIdempotent(t *testing.T) {
	conn := testutil.NewMockConn()
	s := newTestSession(conn)
	lc := &SessionLifecycle{Logger: zap.NewNop()}
	s.SetLifecycle(lc)
	_ = lc.Start(context.Background(), s)
	_ = lc.Stop(s)
	_ = lc.Stop(s) // should not panic or error
}

func TestSessionLifecycle_ConcurrentStop(t *testing.T) {
	conn := testutil.NewMockConn()
	s := newTestSession(conn)
	lc := &SessionLifecycle{Logger: zap.NewNop()}
	s.SetLifecycle(lc)
	_ = lc.Start(context.Background(), s)

	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = lc.Stop(s)
		}()
	}
	wg.Wait()
}

func TestSessionLifecycle_Relogin(t *testing.T) {
	oldConn := testutil.NewMockConn()
	s := newTestSession(oldConn)
	lc := &SessionLifecycle{Logger: zap.NewNop()}
	s.SetLifecycle(lc)
	_ = lc.Start(context.Background(), s)
	if _, ok := s.State().Transition(StatusInit, StatusListening); !ok {
		t.Fatal("expected transition to Listening")
	}

	newConn := testutil.NewMockConn()
	if err := lc.Relogin(s, newConn); err != nil {
		t.Fatal(err)
	}
	// Poll until conn is swapped.
	for i := 0; i < 100; i++ {
		if s.Conn() == newConn {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if s.Conn() != newConn {
		t.Fatal("expected conn to be swapped")
	}
	_ = lc.Stop(s)
}

func TestSessionLifecycle_ReadAndDispatch(t *testing.T) {
	conn := testutil.NewMockConn()
	s := newTestSession(conn)
	lc := &SessionLifecycle{Logger: zap.NewNop()}
	s.SetLifecycle(lc)

	_ = lc.Start(context.Background(), s)

	base := &protocol.Base{MsgId: 42, Seq: 1}
	data, _ := protocol.Marshal(base)
	conn.EnqueueRead(data)

	// Wait for read goroutine to parse and mainLoop to echo it back.
	var written []byte
	for i := 0; i < 1000; i++ {
		written = conn.Written()
		if len(written) > 0 {
			break
		}
		time.Sleep(time.Millisecond)
	}
	_ = lc.Stop(s)

	if len(written) == 0 {
		t.Fatal("expected message to be echoed")
	}
	decoded, err := protocol.Unmarshal(written)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.MsgId != 42 {
		t.Fatalf("expected msg 42, got %d", decoded.MsgId)
	}
}

func TestDefaultSession_Send(t *testing.T) {
	conn := testutil.NewMockConn()
	s := newTestSession(conn)
	base := &protocol.Base{MsgId: 1, Seq: 1}
	if err := s.Send(context.Background(), base); err != nil {
		t.Fatal(err)
	}
	written := conn.Written()
	decoded, err := protocol.Unmarshal(written)
	if err != nil {
		t.Fatal(err)
	}
	if decoded.MsgId != 1 {
		t.Fatalf("expected msg 1, got %d", decoded.MsgId)
	}
}

func TestDefaultSession_Data(t *testing.T) {
	s := New(fakeNetConn{})
	s.SetData("key", "val")
	if s.GetData("key") != "val" {
		t.Fatal("data mismatch")
	}
}

func TestDefaultSession_Reset(t *testing.T) {
	oldConn := testutil.NewMockConn()
	s := New(oldConn)
	s.SetUID(1)
	s.SetUserID("u1")
	s.SetData("k", "v")

	newConn := testutil.NewMockConn()
	s.Reset(newConn, 2, "u2")

	if s.UID() != 2 {
		t.Fatalf("expected uid 2, got %d", s.UID())
	}
	if s.UserID() != "u2" {
		t.Fatalf("expected userID u2, got %s", s.UserID())
	}
	if s.Conn() != newConn {
		t.Fatal("expected conn to be swapped")
	}
	if s.GetData("k") != nil {
		t.Fatal("expected data cleared")
	}
	if s.state.Status() != StatusInit {
		t.Fatalf("expected status Init, got %v", s.state.Status())
	}
}

type fakeNetConn struct{}

func (fakeNetConn) Read(p []byte) (n int, err error)   { return 0, nil }
func (fakeNetConn) Write(p []byte) (n int, err error)  { return len(p), nil }
func (fakeNetConn) Close() error                       { return nil }
func (fakeNetConn) LocalAddr() net.Addr                { return nil }
func (fakeNetConn) RemoteAddr() net.Addr               { return nil }
func (fakeNetConn) SetDeadline(t time.Time) error      { return nil }
func (fakeNetConn) SetReadDeadline(t time.Time) error  { return nil }
func (fakeNetConn) SetWriteDeadline(t time.Time) error { return nil }
