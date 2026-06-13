package registry

import (
	"sync"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

// LifecycleRegistry stores lifecycle hooks. It is safe for concurrent use.
type LifecycleRegistry struct {
	mu                      sync.RWMutex
	afterInit               []func(interfaces.Session)
	beforeStartRealAgent    []func(interfaces.Session) error
	beforeStopRealAgent     []func(interfaces.Session) error
	beforeStartVirtualAgent []func(interfaces.Session) error
	beforeStopVirtualAgent  []func(interfaces.Session) error
}

// NewLifecycle creates an empty LifecycleRegistry.
func NewLifecycle() *LifecycleRegistry {
	return &LifecycleRegistry{}
}

// RegisterAfterInit registers a hook called after a session is initialized.
func (l *LifecycleRegistry) RegisterAfterInit(h func(interfaces.Session)) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.afterInit = append(l.afterInit, h)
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

// RegisterBeforeStartVirtualAgent registers a hook called before a virtual agent starts.
func (l *LifecycleRegistry) RegisterBeforeStartVirtualAgent(h func(interfaces.Session) error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beforeStartVirtualAgent = append(l.beforeStartVirtualAgent, h)
}

// RegisterBeforeStopVirtualAgent registers a hook called before a virtual agent stops.
func (l *LifecycleRegistry) RegisterBeforeStopVirtualAgent(h func(interfaces.Session) error) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.beforeStopVirtualAgent = append(l.beforeStopVirtualAgent, h)
}

// InvokeAfterInit invokes all after-init hooks.
func (l *LifecycleRegistry) InvokeAfterInit(agent interfaces.Session) {
	l.mu.RLock()
	defer l.mu.RUnlock()
	for _, h := range l.afterInit {
		h(agent)
	}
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

// InvokeBeforeStartVirtualAgent invokes all before-start-virtual-agent hooks.
func (l *LifecycleRegistry) InvokeBeforeStartVirtualAgent(agent interfaces.Session) error {
	return l.invokeError(l.beforeStartVirtualAgent, agent)
}

// InvokeBeforeStopVirtualAgent invokes all before-stop-virtual-agent hooks.
func (l *LifecycleRegistry) InvokeBeforeStopVirtualAgent(agent interfaces.Session) error {
	return l.invokeError(l.beforeStopVirtualAgent, agent)
}
