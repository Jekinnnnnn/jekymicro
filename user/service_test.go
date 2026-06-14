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
	name  string
	calls int
}

func (m *countingModule) Name() string { return m.name }
func (m *countingModule) Register(svc *Service) {
	svc.Registry().RegisterCS(1, func(agent interfaces.Session, base *protocol.Base) error {
		m.calls++
		return nil
	})
}

func TestService_OnConnectDisconnect(t *testing.T) {
	svc := New()
	defer svc.Stop()

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)

	// Give lifecycle time to start.
	time.Sleep(50 * time.Millisecond)

	svc.OnDisconnect(conn)
}

func TestService_Relogin_KeepsSessionAliveOnOldConnDisconnect(t *testing.T) {
	svc := New()
	defer svc.Stop()

	oldConn := testutil.NewMockConn()
	svc.OnConnect(oldConn)
	time.Sleep(50 * time.Millisecond)

	if err := svc.RegisterAgent(oldConn, "user1", 1001); err != nil {
		t.Fatal(err)
	}

	newConn := testutil.NewMockConn()
	if err := svc.Manager().ReloginAgent(context.Background(), "user1", newConn); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 100; i++ {
		if agent, _ := svc.Manager().GetAgent(context.Background(), "user1"); agent != nil && agent.Conn() == newConn {
			break
		}
		time.Sleep(10 * time.Millisecond)
	}

	agent, err := svc.Manager().GetAgent(context.Background(), "user1")
	if err != nil {
		t.Fatal(err)
	}
	if agent == nil || agent.Conn() != newConn {
		t.Fatal("expected conn to be swapped to newConn")
	}

	// Disconnecting the old conn should NOT kill the session.
	svc.OnDisconnect(oldConn)
	agent, _ = svc.Manager().GetAgent(context.Background(), "user1")
	if agent == nil {
		t.Fatal("expected session to remain after old conn disconnect")
	}
	if agent.Conn() != newConn {
		t.Fatal("expected session to still use newConn")
	}

	// Disconnecting the new conn should kill it.
	svc.OnDisconnect(newConn)
	agent, _ = svc.Manager().GetAgent(context.Background(), "user1")
	if agent != nil {
		t.Fatal("expected session to be removed after new conn disconnect")
	}
}

func TestService_RegisterAgent_Kickout_OldConnDisconnectDoesNotKillNewAgent(t *testing.T) {
	svc := New()
	defer svc.Stop()

	oldConn := testutil.NewMockConn()
	svc.OnConnect(oldConn)
	time.Sleep(50 * time.Millisecond)

	if err := svc.RegisterAgent(oldConn, "user1", 1001); err != nil {
		t.Fatal(err)
	}

	// New login on a different connection kicks out the old agent.
	newConn := testutil.NewMockConn()
	svc.OnConnect(newConn)
	time.Sleep(50 * time.Millisecond)
	if err := svc.RegisterAgent(newConn, "user1", 1002); err != nil {
		t.Fatal(err)
	}

	// The old agent should have been closed by the kickout.
	oldAgent, err := svc.Manager().LookupByConn(context.Background(), oldConn)
	if err != nil {
		t.Fatal(err)
	}
	if oldAgent == nil {
		t.Fatal("expected old conn mapping to still exist until disconnect")
	}

	// Disconnecting the old connection must NOT unregister the new agent.
	svc.OnDisconnect(oldConn)

	newAgent, err := svc.Manager().GetAgent(context.Background(), "user1")
	if err != nil {
		t.Fatal(err)
	}
	if newAgent == nil {
		t.Fatal("expected new agent to remain registered after old conn disconnect")
	}
	if newAgent.UID() != 1002 {
		t.Fatalf("expected new agent uid 1002, got %d", newAgent.UID())
	}

	// Disconnecting the new connection should finally remove it.
	svc.OnDisconnect(newConn)
	newAgent, _ = svc.Manager().GetAgent(context.Background(), "user1")
	if newAgent != nil {
		t.Fatal("expected new agent removed after new conn disconnect")
	}
}

func TestService_RegisterAgent(t *testing.T) {
	svc := New()
	defer svc.Stop()

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)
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
	time.Sleep(50 * time.Millisecond)

	base := &protocol.Base{MsgId: 1, Seq: 1}
	data, _ := protocol.Marshal(base)
	svc.OnPacket(conn, data)

	if !called {
		t.Fatal("expected handler to be called")
	}
}

func TestService_ModuleRegistersHandler(t *testing.T) {
	m := &countingModule{name: "counter"}
	svc := New()
	defer svc.Stop()
	svc.RegisterModule(m)

	conn := testutil.NewMockConn()
	svc.OnConnect(conn)
	time.Sleep(50 * time.Millisecond)

	base := &protocol.Base{MsgId: 1, Seq: 1}
	data, _ := protocol.Marshal(base)
	svc.OnPacket(conn, data)

	if m.calls != 1 {
		t.Fatalf("expected handler called 1 time, got %d", m.calls)
	}
}

func TestService_WithOptions(t *testing.T) {
	logger := zap.NewNop()
	svc := New(WithLogger(logger))
	if svc.logger != logger {
		t.Fatal("expected logger to be set")
	}
}
