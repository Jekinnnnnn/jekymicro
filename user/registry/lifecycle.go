package registry

import (
	"sync"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

// LifecycleRegistry stores lifecycle hooks for real-agent start/stop.
// It is safe for concurrent use.
type LifecycleRegistry struct {
	mu                   sync.RWMutex
	beforeStartRealAgent []func(interfaces.Session) error
	beforeStopRealAgent  []func(interfaces.Session) error
}

// NewLifecycle creates an empty LifecycleRegistry.
func NewLifecycle() *LifecycleRegistry {
	return &LifecycleRegistry{}
}

// RegisterBeforeStartRealAgent registers a hook called before a real agent starts listening.
func (l *LifecycleRegistry) RegisterBeforeStartRealAgent(h func(interfaces.Session) error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beforeStartRealAgent = append(l.beforeStartRealAgent, h)
}

// RegisterBeforeStopRealAgent registers a hook called before a real agent stops.
func (l *LifecycleRegistry) RegisterBeforeStopRealAgent(h func(interfaces.Session) error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beforeStopRealAgent = append(l.beforeStopRealAgent, h)
}

func (l *LifecycleRegistry) invokeError(list []func(interfaces.Session) error, agent interfaces.Session) error {
	l.mu.RLock()
	defer l.mu.RUnlock()
	for _, h := range list {
		if err := h(agent); err != nil {
			return err
		}
	}
	return nil
}

// InvokeBeforeStartRealAgent invokes all before-start-real-agent hooks, returning the first error.
func (l *LifecycleRegistry) InvokeBeforeStartRealAgent(agent interfaces.Session) error {
	return l.invokeError(l.beforeStartRealAgent, agent)
}

// InvokeBeforeStopRealAgent invokes all before-stop-real-agent hooks, returning the first error.
func (l *LifecycleRegistry) InvokeBeforeStopRealAgent(agent interfaces.Session) error {
	return l.invokeError(l.beforeStopRealAgent, agent)
}
