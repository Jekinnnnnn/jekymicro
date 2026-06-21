package plugin

import (
	"context"
	"testing"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/pluginapi"
	"github.com/jekymicro/jekymicro/user/registry"
)

// TestExamplePlugins_AllHandlerTypes verifies that the four user plugin
// handler types (CS, SS, Forward, Cyclic) can all be registered through the
// plugin registrar and invoked via the host registry.
func TestExamplePlugins_AllHandlerTypes(t *testing.T) {
	reg := registry.New()
	pr := &pluginRegistrar{registry: reg}

	pr.ReplaceCS(1, func(agent pluginapi.Agent, base *protocol.Base) error {
		return nil
	})
	pr.ReplaceSS(2, func(agent pluginapi.Agent, base *protocol.Base) error {
		return nil
	})
	pr.ReplaceForward(3, func(agent pluginapi.Agent, base *protocol.Base) error {
		return nil
	})
	pr.ReplaceCyclic(1, func(agent pluginapi.Agent) error {
		return nil
	})

	if err := reg.Dispatch(fakePluginAgent{}, &protocol.Base{MsgId: 1}); err != nil {
		t.Fatalf("CS dispatch failed: %v", err)
	}
	if err := reg.Dispatch(fakePluginAgent{}, &protocol.Base{MsgId: 2}); err != nil {
		t.Fatalf("SS dispatch failed: %v", err)
	}
	if err := reg.Dispatch(fakePluginAgent{}, &protocol.Base{MsgId: 3}); err != nil {
		t.Fatalf("Forward dispatch failed: %v", err)
	}
	if err := reg.InvokeCyclic(context.Background(), fakePluginAgent{}); err != nil {
		t.Fatalf("Cyclic invocation failed: %v", err)
	}
}
