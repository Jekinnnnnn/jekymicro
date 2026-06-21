package manager

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/internal/testutil"
	usernet "github.com/jekymicro/jekymicro/user/net"
	"github.com/jekymicro/jekymicro/user/session"
)

func testManagerConfig() Config {
	cfg := DefaultConfig()
	cfg.WriterPool = usernet.InitAllWriteWorker()
	return cfg
}

func newFakeSession(userID string) *fakeSession {
	f := &fakeSession{FakeSession: testutil.NewFakeSession()}
	f.UserIDVal = userID
	return f
}

// fakeSession wraps testutil.FakeSession and adds the reloginer behavior used
// by this package's tests.
type fakeSession struct {
	*testutil.FakeSession
	relogin    net.Conn
	reloginErr error
}

func (f *fakeSession) HandleRelogin(conn net.Conn) error {
	f.relogin = conn
	return f.reloginErr
}

func registerTestAgent(t *testing.T, m *Manager, conn net.Conn, userID string, uid uint64) interfaces.Session {
	t.Helper()
	if _, err := m.OnConnect(context.Background(), conn); err != nil {
		t.Fatal(err)
	}
	agent, err := m.RegisterAgent(context.Background(), conn, userID, uid)
	if err != nil {
		t.Fatal(err)
	}
	return agent
}

func TestManager_OnConnect_CreatesSession(t *testing.T) {
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())

	conn := testutil.NewMockConn()
	sess, err := m.OnConnect(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if sess == nil {
		t.Fatal("expected session")
	}
	got, err := m.LookupByConn(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if got != sess {
		t.Fatal("expected conn mapped to created session")
	}
}

func TestManager_RegisterOnConnect(t *testing.T) {
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())

	conn := testutil.NewMockConn()
	agent, err := m.RegisterOnConnect(context.Background(), conn, "u1", 1)
	if err != nil {
		t.Fatal(err)
	}
	if agent == nil {
		t.Fatal("expected agent")
	}
	if agent.UserID() != "u1" {
		t.Fatalf("expected userID u1, got %s", agent.UserID())
	}
	if agent.UID() != 1 {
		t.Fatalf("expected uid 1, got %d", agent.UID())
	}

	got, err := m.GetAgent(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if got != agent {
		t.Fatal("expected registered agent")
	}
}

func TestManager_RegisterGetAgent(t *testing.T) {
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())

	conn := testutil.NewMockConn()
	agent := registerTestAgent(t, m, conn, "u1", 1)
	if agent.UserID() != "u1" {
		t.Fatalf("got %s", agent.UserID())
	}
	if agent.UID() != 1 {
		t.Fatalf("expected uid 1, got %d", agent.UID())
	}

	got, err := m.GetAgent(context.Background(), "u1")
	if err != nil {
		t.Fatal(err)
	}
	if got != agent {
		t.Fatal("expected same agent")
	}
}

func TestManager_RegisterKicksOutDuplicate(t *testing.T) {
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())

	oldConn := testutil.NewMockConn()
	old := registerTestAgent(t, m, oldConn, "u1", 1)

	newConn := testutil.NewMockConn()
	newAgent := registerTestAgent(t, m, newConn, "u1", 2)

	got, _ := m.GetAgent(context.Background(), "u1")
	if got != newAgent {
		t.Fatal("expected new agent to be registered")
	}
	if got == old {
		t.Fatal("expected old agent to be kicked out")
	}
}

func TestManager_UnregisterMovesToSleepPool(t *testing.T) {
	cfg := testManagerConfig()
	cfg.SleepPoolMax = 2
	m := New(cfg)
	defer m.StopAll(context.Background())

	conn := testutil.NewMockConn()
	agent := registerTestAgent(t, m, conn, "u1", 1)
	if err := m.UnregisterAgent(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.GetAgent(context.Background(), "u1"); got != nil {
		t.Fatal("expected agent unregistered")
	}

	// Re-registering the same userID with a new conn should reuse the pooled session.
	newConn := testutil.NewMockConn()
	reused, err := m.OnConnect(context.Background(), newConn)
	if err != nil {
		t.Fatal(err)
	}
	if reused == agent {
		t.Fatal("OnConnect should create a fresh pre-session")
	}
	registered, err := m.RegisterAgent(context.Background(), newConn, "u1", 2)
	if err != nil {
		t.Fatal(err)
	}
	if registered != agent {
		t.Fatalf("expected reused agent %p, got %p", agent, registered)
	}
	if registered.UID() != 2 {
		t.Fatalf("expected uid 2, got %d", registered.UID())
	}
}

func TestManager_FetchOnlineUsers(t *testing.T) {
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())
	ctx := context.Background()
	for _, id := range []string{"a", "b", "c"} {
		conn := testutil.NewMockConn()
		registerTestAgent(t, m, conn, id, 0)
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
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())

	oldConn := testutil.NewMockConn()
	agent := registerTestAgent(t, m, oldConn, "u1", 1)

	newConn := testutil.NewMockConn()
	if err := m.ReloginAgent(context.Background(), "u1", newConn); err != nil {
		t.Fatal(err)
	}

	// Poll until conn is swapped.
	for i := 0; i < 100; i++ {
		if agent.Conn() == newConn {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}
	if agent.Conn() != newConn {
		t.Fatal("expected conn to be swapped")
	}
}

func TestManager_StopAgent(t *testing.T) {
	m := New(testManagerConfig())
	defer m.StopAll(context.Background())

	conn := testutil.NewMockConn()
	agent := registerTestAgent(t, m, conn, "u1", 1)
	if err := m.StopAgent(context.Background(), "u1"); err != nil {
		t.Fatal(err)
	}
	if got, _ := m.GetAgent(context.Background(), "u1"); got != nil {
		t.Fatal("expected agent stopped")
	}
	if agent.(*session.DefaultSession).State().Status() != session.StatusClosing {
		t.Fatalf("expected Closing status, got %v", agent.(*session.DefaultSession).State().Status())
	}
}

func TestManager_ConnRegisterLookupUnregister(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())

	agent := newFakeSession("u1")
	conn := testutil.NewMockConn()

	if err := m.RegisterConn(context.Background(), conn, agent); err != nil {
		t.Fatal(err)
	}
	got, err := m.LookupByConn(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if got != agent {
		t.Fatal("expected same agent")
	}

	removed, err := m.UnregisterConn(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if removed != agent {
		t.Fatal("expected removed agent")
	}

	got, err = m.LookupByConn(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil after unregister")
	}
}

func TestManager_ConnSwap(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())

	agent := newFakeSession("u1")
	oldConn := testutil.NewMockConn()
	newConn := testutil.NewMockConn()

	if err := m.RegisterConn(context.Background(), oldConn, agent); err != nil {
		t.Fatal(err)
	}
	if err := m.SwapConn(context.Background(), oldConn, newConn, agent); err != nil {
		t.Fatal(err)
	}

	got, err := m.LookupByConn(context.Background(), newConn)
	if err != nil {
		t.Fatal(err)
	}
	if got != agent {
		t.Fatal("expected agent under new conn")
	}

	got, err = m.LookupByConn(context.Background(), oldConn)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil under old conn")
	}
}

func TestManager_ConnLookup_NotFound(t *testing.T) {
	m := New(DefaultConfig())
	defer m.StopAll(context.Background())

	conn := testutil.NewMockConn()
	got, err := m.LookupByConn(context.Background(), conn)
	if err != nil {
		t.Fatal(err)
	}
	if got != nil {
		t.Fatal("expected nil for unknown conn")
	}
}

func TestManager_StopAll_Idempotent(t *testing.T) {
	m := New(testManagerConfig())
	conn := testutil.NewMockConn()
	registerTestAgent(t, m, conn, "u1", 1)
	ctx := context.Background()
	if err := m.StopAll(ctx); err != nil {
		t.Fatalf("first StopAll failed: %v", err)
	}
	if err := m.StopAll(ctx); err != nil {
		t.Fatalf("second StopAll failed: %v", err)
	}
	// Idempotency: calling StopAll twice must not panic or error.
}

func TestSleepPool_Bounded(t *testing.T) {
	p := NewSleepPool(2, time.Hour)
	a1 := newFakeSession("a1")
	a2 := newFakeSession("a2")
	a3 := newFakeSession("a3")
	p.Put(a1)
	p.Put(a2)
	p.Put(a3) // pool full, newest is dropped and closed
	if !a3.Closed {
		t.Fatal("expected a3 closed when dropped from full pool")
	}
	if a1.Closed || a2.Closed {
		t.Fatal("expected a1 and a2 kept")
	}
	got := p.Get()
	if got != a2 {
		t.Fatalf("expected LIFO pop a2, got %v", got)
	}
}

func TestSleepPool_TTL(t *testing.T) {
	p := NewSleepPool(2, 100*time.Millisecond)
	a1 := newFakeSession("a1")
	a2 := newFakeSession("a2")
	p.Put(a1)
	time.Sleep(60 * time.Millisecond)
	p.Put(a2)
	time.Sleep(60 * time.Millisecond) // a1 > 100ms old, a2 < 100ms old
	got := p.Get()
	if got != a2 {
		t.Fatalf("expected a2 after a1 expired, got %v", got)
	}
	if !a1.Closed {
		t.Fatal("expected a1 closed by TTL eviction")
	}
}
