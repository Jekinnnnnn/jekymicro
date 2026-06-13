package manager

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
)

type fakeSession struct {
	userID   string
	closed   bool
	relogin  net.Conn
	reloginErr error
}

func (f *fakeSession) UID() uint64 { return 0 }
func (f *fakeSession) UserID() string { return f.userID }
func (f *fakeSession) Conn() net.Conn { return nil }
func (f *fakeSession) Send(ctx context.Context, base *protocol.Base) error { return nil }
func (f *fakeSession) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	return nil, nil
}
func (f *fakeSession) GetData(key string) interface{} { return nil }
func (f *fakeSession) SetData(key string, val interface{}) {}
func (f *fakeSession) Close() error {
	f.closed = true
	return nil
}
func (f *fakeSession) HandleRelogin(conn net.Conn) error {
	f.relogin = conn
	return f.reloginErr
}

func TestManager_RegisterGetAgent(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())
	agent := &fakeSession{userID: "u1"}
	got, err := m.RegisterAgent(context.Background(), interfaces.InitArgs{UserID: "u1", Agent: agent})
	if err != nil {
		t.Fatal(err)
	}
	if got.UserID() != "u1" {
		t.Fatalf("got %s", got.UserID())
	}

	got2, err := m.GetAgent(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if got2 != agent {
		t.Fatal("expected same agent")
	}
}

func TestManager_RegisterKicksOutDuplicate(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())
	old := &fakeSession{userID: "u1"}
	if _, err := m.RegisterAgent(context.Background(), interfaces.InitArgs{UserID: "u1", Agent: old}); err != nil {
		t.Fatal(err)
	}
	newAgent := &fakeSession{userID: "u1"}
	if _, err := m.RegisterAgent(context.Background(), interfaces.InitArgs{UserID: "u1", Agent: newAgent}); err != nil {
		t.Fatal(err)
	}
	if !old.closed {
		t.Fatal("expected old agent to be kicked out")
	}
	got, _ := m.GetAgent(context.Background(), "u1")
	if got != newAgent {
		t.Fatal("expected new agent to be registered")
	}
}

func TestManager_UnregisterMovesToSleepPool(t *testing.T) {
	cfg := DefaultConfig()
	cfg.SleepPoolMax = 2
	m := New(cfg)
	defer m.StopAll(context.Background())
	agent := &fakeSession{userID: "u1"}
	if _, err := m.RegisterAgent(context.Background(), interfaces.InitArgs{UserID: "u1", Agent: agent}); err != nil {
		t.Fatal(err)
	}
	if err := m.UnregisterAgent(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.GetAgent(context.Background(), "u1"); got != nil {
		t.Fatal("expected agent unregistered")
	}
	if agent.closed {
		t.Fatal("expected agent to be pooled, not closed")
	}
}

func TestManager_FetchOnlineUsers(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c"} {
		if _, err := m.RegisterAgent(ctx, interfaces.InitArgs{UserID: id, Agent: &fakeSession{userID: id}}); err != nil {
			t.Fatal(err)
		}
	}
	ids, err := m.FetchOnlineUsers(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(ids) != 3 {
		t.Fatalf("expected 3, got %d", len(ids))
	}
}

func TestManager_Relogin(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())
	agent := &fakeSession{userID: "u1"}
	if _, err := m.RegisterAgent(context.Background(), interfaces.InitArgs{UserID: "u1", Agent: agent}); err != nil {
		t.Fatal(err)
	}
	newConn := &fakeConn{}
	if err := m.ReloginAgent(context.Background(), "u1", newConn); err != nil {
		t.Fatal(err)
	}
	if agent.relogin != newConn {
		t.Fatal("expected relogin to receive new conn")
	}
}

func TestManager_StopAgent(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())
	agent := &fakeSession{userID: "u1"}
	if _, err := m.RegisterAgent(context.Background(), interfaces.InitArgs{UserID: "u1", Agent: agent}); err != nil {
		t.Fatal(err)
	}
	if err := m.StopAgent(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
	if !agent.closed {
		t.Fatal("expected agent closed")
	}
}

func TestSleepPool_Bounded(t *testing.T) {
	p := NewSleepPool(2, time.Hour)
	a1 := &fakeSession{userID: "a1"}
	a2 := &fakeSession{userID: "a2"}
	a3 := &fakeSession{userID: "a3"}
	p.Put(a1)
	p.Put(a2)
	p.Put(a3) // pool full, newest is dropped and closed
	if !a3.closed {
		t.Fatal("expected a3 closed when dropped from full pool")
	}
	if a1.closed || a2.closed {
		t.Fatal("expected a1 and a2 kept")
	}
	got := p.Get()
	if got != a2 {
		t.Fatalf("expected LIFO pop a2, got %v", got)
	}
}

func TestSleepPool_TTL(t *testing.T) {
	p := NewSleepPool(2, 100*time.Millisecond)
	a1 := &fakeSession{userID: "a1"}
	a2 := &fakeSession{userID: "a2"}
	p.Put(a1)
	time.Sleep(60 * time.Millisecond)
	p.Put(a2)
	time.Sleep(60 * time.Millisecond) // a1 > 100ms old, a2 < 100ms old
	got := p.Get()
	if got != a2 {
		t.Fatalf("expected a2 after a1 expired, got %v", got)
	}
	if !a1.closed {
		t.Fatal("expected a1 closed by TTL eviction")
	}
}

type fakeConn struct{}

func (fakeConn) Read(p []byte) (n int, err error)   { return 0, nil }
func (fakeConn) Write(p []byte) (n int, err error)  { return len(p), nil }
func (fakeConn) Close() error                       { return nil }
func (fakeConn) LocalAddr() net.Addr                { return nil }
func (fakeConn) RemoteAddr() net.Addr               { return nil }
func (fakeConn) SetDeadline(t time.Time) error      { return nil }
func (fakeConn) SetReadDeadline(t time.Time) error  { return nil }
func (fakeConn) SetWriteDeadline(t time.Time) error { return nil }
