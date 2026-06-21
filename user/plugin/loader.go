package plugin

import (
	"context"
	"errors"
	"plugin"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/pluginapi"
	"github.com/jekymicro/jekymicro/user/registry"
)

// Load opens a Go plugin at path and registers its handlers with reg.
func Load(path string, reg *registry.Registry) error {
	p, err := plugin.Open(path)
	if err != nil {
		return err
	}
	sym, err := p.Lookup("PluginRegister")
	if err != nil {
		return err
	}
	register, ok := sym.(func(pluginapi.Registrar))
	if !ok {
		return errors.New("PluginRegister has wrong signature")
	}
	register(&pluginRegistrar{registry: reg})
	return nil
}

// pluginRegistrar adapts the pluginapi.Registrar contract to the host Registry.
// A small pluginAgent wrapper bridges interfaces.Session to pluginapi.Agent so
// that the plugin API can keep its context-free Send signature.
type pluginRegistrar struct {
	registry *registry.Registry
}

var _ pluginapi.Registrar = (*pluginRegistrar)(nil)

func (p *pluginRegistrar) ReplaceCS(msgId uint32, h pluginapi.CSProtoHandler) {
	p.registry.RegisterCS(msgId, adaptCS(h))
}

func (p *pluginRegistrar) ReplaceSS(msgId uint32, h pluginapi.SSProtoHandler) {
	p.registry.RegisterSS(msgId, adaptSS(h))
}

func (p *pluginRegistrar) ReplaceForward(msgId uint32, h pluginapi.ForwardProtoHandler) {
	p.registry.RegisterForward(msgId, adaptForward(h))
}

func (p *pluginRegistrar) ReplaceCyclic(id uint32, h pluginapi.CyclicHandler) {
	p.registry.RegisterCyclic(id, adaptCyclic(h))
}

func adaptCS(h pluginapi.CSProtoHandler) registry.CSProtoHandler {
	return func(agent interfaces.Session, base *protocol.Base) error {
		return h(&pluginAgent{agent: agent}, base)
	}
}

func adaptSS(h pluginapi.SSProtoHandler) registry.SSProtoHandler {
	return func(agent interfaces.Session, base *protocol.Base) error {
		return h(&pluginAgent{agent: agent}, base)
	}
}

func adaptForward(h pluginapi.ForwardProtoHandler) registry.ForwardProtoHandler {
	return func(agent interfaces.Session, base *protocol.Base) error {
		return h(&pluginAgent{agent: agent}, base)
	}
}

func adaptCyclic(h pluginapi.CyclicHandler) registry.CyclicHandler {
	return func(ctx context.Context, agent interfaces.Session) error {
		return h(&pluginAgent{agent: agent})
	}
}

// pluginAgent adapts interfaces.Session to pluginapi.Agent. The plugin API
// keeps a context-free Send signature for backward compatibility.
type pluginAgent struct {
	agent interfaces.Session
}

func (p *pluginAgent) UID() uint64  { return p.agent.UID() }
func (p *pluginAgent) UserID() string { return p.agent.UserID() }
func (p *pluginAgent) Send(base *protocol.Base) error {
	return p.agent.Send(context.Background(), base)
}
