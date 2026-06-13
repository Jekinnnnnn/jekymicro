package registry

import (
	"fmt"
	"sync"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
)

// CSProtoHandler handles client->server protocol messages.
type CSProtoHandler func(agent interfaces.Session, base *protocol.Base) error

// SSProtoHandler handles server->server protocol messages.
type SSProtoHandler func(agent interfaces.Session, base *protocol.Base) error

// ForwardProtoHandler handles forwarded protocol messages.
type ForwardProtoHandler func(agent interfaces.Session, base *protocol.Base) error

// Registry stores protocol handlers. It is safe for concurrent use.
type Registry struct {
	mu              sync.RWMutex
	csHandlers      map[uint32]CSProtoHandler
	ssHandlers      map[uint32]SSProtoHandler
	forwardHandlers map[uint32]ForwardProtoHandler
}

// New creates an empty Registry.
func New() *Registry {
	return &Registry{
		csHandlers:      make(map[uint32]CSProtoHandler),
		ssHandlers:      make(map[uint32]SSProtoHandler),
		forwardHandlers: make(map[uint32]ForwardProtoHandler),
	}
}

// RegisterCS registers a client->server handler for msgId.
func (r *Registry) RegisterCS(msgId uint32, h CSProtoHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.csHandlers[msgId] = h
}

// RegisterSS registers a server->server handler for msgId.
func (r *Registry) RegisterSS(msgId uint32, h SSProtoHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.ssHandlers[msgId] = h
}

// RegisterForward registers a forward handler for msgId.
func (r *Registry) RegisterForward(msgId uint32, h ForwardProtoHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.forwardHandlers[msgId] = h
}

// ReplaceCS replaces (or registers) a client->server handler. Used by plugins.
func (r *Registry) ReplaceCS(msgId uint32, h CSProtoHandler) {
	r.RegisterCS(msgId, h)
}

// ReplaceSS replaces (or registers) a server->server handler. Used by plugins.
func (r *Registry) ReplaceSS(msgId uint32, h SSProtoHandler) {
	r.RegisterSS(msgId, h)
}

// ReplaceForward replaces (or registers) a forward handler. Used by plugins.
func (r *Registry) ReplaceForward(msgId uint32, h ForwardProtoHandler) {
	r.RegisterForward(msgId, h)
}

// Dispatch invokes the highest-priority handler for base.MsgId: Forward > CS > SS.
func (r *Registry) Dispatch(agent interfaces.Session, base *protocol.Base) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	if h, ok := r.forwardHandlers[base.MsgId]; ok {
		return h(agent, base)
	}
	if h, ok := r.csHandlers[base.MsgId]; ok {
		return h(agent, base)
	}
	if h, ok := r.ssHandlers[base.MsgId]; ok {
		return h(agent, base)
	}
	return fmt.Errorf("no handler for msg %d", base.MsgId)
}
