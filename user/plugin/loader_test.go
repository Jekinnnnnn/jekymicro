package plugin

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/pluginapi"
	"github.com/jekymicro/jekymicro/user/registry"
)

type fakePluginAgent struct{}

func (fakePluginAgent) UID() uint64                                   { return 42 }
func (fakePluginAgent) UserID() string                                { return "" }
func (fakePluginAgent) Conn() net.Conn                                { return nil }
func (fakePluginAgent) Send(ctx context.Context, base *protocol.Base) error { return nil }
func (fakePluginAgent) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	return nil, nil
}
func (fakePluginAgent) GetData(key string) interface{} { return nil }
func (fakePluginAgent) SetData(key string, val interface{}) {}
func (fakePluginAgent) Close() error                     { return nil }

func TestPluginRegistrar_ReplaceCS(t *testing.T) {
	reg := registry.New()
	called := false
	var seenUID uint64

	pr := &pluginRegistrar{registry: reg}
	pr.ReplaceCS(1, func(agent pluginapi.Agent, base *protocol.Base) error {
		called = true
		seenUID = agent.UID()
		return nil
	})

	err := reg.Dispatch(fakePluginAgent{}, &protocol.Base{MsgId: 1})
	if err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected plugin handler to be called")
	}
	if seenUID != 42 {
		t.Fatalf("expected uid 42, got %d", seenUID)
	}
}

func TestPluginRegistrar_ReplaceSS(t *testing.T) {
	reg := registry.New()
	pr := &pluginRegistrar{registry: reg}
	pr.ReplaceSS(2, func(agent pluginapi.Agent, base *protocol.Base) error {
		return nil
	})
	if err := reg.Dispatch(fakePluginAgent{}, &protocol.Base{MsgId: 2}); err != nil {
		t.Fatal(err)
	}
}

func TestPluginRegistrar_ReplaceForward(t *testing.T) {
	reg := registry.New()
	pr := &pluginRegistrar{registry: reg}
	pr.ReplaceForward(3, func(agent pluginapi.Agent, base *protocol.Base) error {
		return nil
	})
	if err := reg.Dispatch(fakePluginAgent{}, &protocol.Base{MsgId: 3}); err != nil {
		t.Fatal(err)
	}
}

func TestPluginRegistrar_ReplaceCyclic(t *testing.T) {
	reg := registry.New()
	pr := &pluginRegistrar{registry: reg}

	called := false
	pr.ReplaceCyclic(1, func(agent pluginapi.Agent) error {
		called = true
		if agent.UID() != 42 {
			t.Fatalf("expected uid 42, got %d", agent.UID())
		}
		return nil
	})

	if err := reg.InvokeCyclic(context.Background(), fakePluginAgent{}); err != nil {
		t.Fatal(err)
	}
	if !called {
		t.Fatal("expected cyclic handler to be called")
	}
}

func TestPluginRegistrar_ReplaceCyclic_Override(t *testing.T) {
	reg := registry.New()
	pr := &pluginRegistrar{registry: reg}

	pr.ReplaceCyclic(1, func(agent pluginapi.Agent) error {
		return errors.New("first")
	})
	pr.ReplaceCyclic(1, func(agent pluginapi.Agent) error {
		return nil
	})

	if err := reg.InvokeCyclic(context.Background(), fakePluginAgent{}); err != nil {
		t.Fatal(err)
	}
}

var _ interfaces.Session = (*fakePluginAgent)(nil)
