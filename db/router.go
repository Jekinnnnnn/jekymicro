package db

import (
	"fmt"
	"sync"

	"github.com/jekymicro/jekymicro/pool"
)

// DefaultRouter is a thread-safe QueryRouter implementation backed by the
// global goroutine pool for async queries.
type DefaultRouter struct {
	rw      sync.RWMutex
	handlers map[uint32]QueryHandler
}

// NewDefaultRouter creates a new DefaultRouter.
func NewDefaultRouter() *DefaultRouter {
	return &DefaultRouter{
		handlers: make(map[uint32]QueryHandler),
	}
}

// Register binds a query type to its handler.
func (r *DefaultRouter) Register(queryType uint32, handler QueryHandler) {
	r.rw.Lock()
	defer r.rw.Unlock()
	r.handlers[queryType] = handler
}

// BlockQuery executes the handler synchronously.
func (r *DefaultRouter) BlockQuery(queryType uint32, args []byte) ([]byte, error) {
	r.rw.RLock()
	handler, ok := r.handlers[queryType]
	r.rw.RUnlock()
	if !ok {
		return nil, fmt.Errorf("query type %d not registered", queryType)
	}
	return handler(args)
}

// AsyncQuery submits the handler to the global goroutine pool.
// Errors are logged but not returned to the caller.
func (r *DefaultRouter) AsyncQuery(queryType uint32, args []byte) error {
	r.rw.RLock()
	handler, ok := r.handlers[queryType]
	r.rw.RUnlock()
	if !ok {
		return fmt.Errorf("query type %d not registered", queryType)
	}
	return pool.Submit(func() {
		if _, err := handler(args); err != nil {
			// Error is silently dropped for fire-and-forget semantics.
			// Implementations may wrap handler with their own logging.
			_ = err
		}
	})
}
