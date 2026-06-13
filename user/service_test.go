package user

import (
	"context"
	"testing"
	"time"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/internal/testutil"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"go.uber.org/zap"
)

type countingModule struct {
	name    string
	attach  int
	detach  int
}

func (m *countingModule) Name() string { return m.name }
func (m *countingModule) OnAttach(agent interfaces.Session) error {
	m.attach++
	return nil
}
func (m *countingModule) OnDetach(agent interfaces.Session) error {
	m.detach++
	return nil
}

func TestService_OnConnectTakeoverDisconnect(t *testing.T) {
	svc := New()
	defer svc.Stop()

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)
	svc.TakeoverConn(conn)

	// Give lifecycle time to start.
	time.Sleep(50 * time.Millisecond)

	svc.OnDisconnect(conn)
}

func TestService_RegisterAgent(t *testing.T) {
	svc := New()
	defer svc.Stop()

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)
	svc.TakeoverConn(conn)
	time.Sleep(50 * time.Millisecond)

	loaderCalled := false
	svc.agentLoader = func(ctx context.Context, agent interfaces.Session, args interfaces.InitArgs) (bool, error) {
		loaderCalled = true
		return true, nil
	}
	authCalled := false
	svc.authSender = func(ctx context.Context, agent interfaces.Session, reconnect bool, sequence uint64) error {
		authCalled = true
		return nil
	}

	if err := svc.RegisterAgent(conn, "user1", 1001); err != nil {
		t.Fatal(err)
	}
	if !loaderCalled {
		t.Fatal("expected agent loader to be called")
	}
	if !authCalled {
		t.Fatal("expected auth sender to be called")
	}

	agent, err := svc.Manager().GetAgent(context.Background(), "user1")
	if err != nil {
		t.Fatal(err)
	}
	if agent == nil {
		t.Fatal("expected agent registered")
	}
	if agent.UID() != 1001 {
		t.Fatalf("expected uid 1001, got %d", agent.UID())
	}
}

func TestService_OnPacket(t *testing.T) {
	svc := New()
	defer svc.Stop()

	called := false
	svc.Registry().RegisterCS(1, func(agent interfaces.Session, base *protocol.Base) error {
		called = true
		return nil
	})

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)
	svc.TakeoverConn(conn)
	time.Sleep(50 * time.Millisecond)

	base := &protocol.Base{MsgId: 1, Seq: 1}
	data, _ := protocol.Marshal(base)
	svc.OnPacket(conn, data)

	if !called {
		t.Fatal("expected handler to be called")
	}
}

func TestService_ModuleLifecycle(t *testing.T) {
	m := &countingModule{name: "counter"}
	svc := New()
	defer svc.Stop()
	svc.RegisterModule(m)

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)
	if m.attach != 1 {
		t.Fatalf("expected attach 1, got %d", m.attach)
	}
	svc.OnDisconnect(conn)
	if m.detach != 1 {
		t.Fatalf("expected detach 1, got %d", m.detach)
	}
}

func TestService_WithOptions(t *testing.T) {
	logger := zap.NewNop()
	svc := New(WithLogger(logger))
	if svc.logger != logger {
		t.Fatal("expected logger to be set")
	}
}
