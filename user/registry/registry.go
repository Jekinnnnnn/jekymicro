package registry

import (
	"context"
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

// CyclicHandler is a host-side periodic session callback that may return an error.
type CyclicHandler func(ctx context.Context, agent interfaces.Session) error

// Registry stores protocol handlers. It is safe for concurrent use.
type Registry struct {
	mu              sync.RWMutex
	csHandlers      map[uint32]CSProtoHandler
	ssHandlers      map[uint32]SSProtoHandler
	forwardHandlers map[uint32]ForwardProtoHandler
	cyclicHandlers  map[uint32]CyclicHandler
}

// New creates an empty Registry.
func New() *Registry {
	return &Registry{
		csHandlers:      make(map[uint32]CSProtoHandler),
		ssHandlers:      make(map[uint32]SSProtoHandler),
		forwardHandlers: make(map[uint32]ForwardProtoHandler),
		cyclicHandlers:  make(map[uint32]CyclicHandler),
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

// RegisterCyclic registers a periodic session callback for id.
func (r *Registry) RegisterCyclic(id uint32, h CyclicHandler) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.cyclicHandlers[id] = h
}

// InvokeCyclic calls all registered cyclic handlers in insertion order.
// It returns the first error encountered and stops invocation.
func (r *Registry) InvokeCyclic(ctx context.Context, agent interfaces.Session) error {
	r.mu.RLock()
	defer r.mu.RUnlock()
	for _, h := range r.cyclicHandlers {
		if err := h(ctx, agent); err != nil {
			return err
		}
	}
	return nil
}

// Dispatch invokes the highest-priority handler for base.MsgId: Forward > CS > SS.
func (r *Registry) Dispatch(agent interfaces.Session, base *protocol.Base) error {
	r.mu.RLock()
	if h, ok := r.forwardHandlers[base.MsgId]; ok {
		r.mu.RUnlock()
		return h(agent, base)
	}
	if h, ok := r.csHandlers[base.MsgId]; ok {
		r.mu.RUnlock()
		return h(agent, base)
	}
	if h, ok := r.ssHandlers[base.MsgId]; ok {
		r.mu.RUnlock()
		return h(agent, base)
	}
	r.mu.RUnlock()
	return fmt.Errorf("no handler for msg %d", base.MsgId)
}
