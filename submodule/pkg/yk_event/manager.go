package yk_event

import (
	"container/list"
)

type EventHandler func(map[string]any)

// Manager event manager definition. for manage events and listeners
// listener should input use pointer
type Listener struct {
	autoRemove bool
	handler    EventHandler
}

type Manager struct {
	eventListeners map[string]*list.List
}

// NewManager create event manager
func NewManager() *Manager {
	em := &Manager{
		eventListeners: make(map[string]*list.List),
	}
	return em
}

// On register a event handler
func (em *Manager) On(name string, handler EventHandler, autoRemove bool) (element *list.Element) {
	listener := Listener{
		autoRemove: autoRemove,
		handler:    handler,
	}

	if listenerList, ok := em.eventListeners[name]; ok {
		element = listenerList.PushBack(listener)
	} else { // first add.
		newListenerList := list.New()
		element = newListenerList.PushBack(listener)
		em.eventListeners[name] = newListenerList
	}
	return
}

// Trigger alias of the method Fire()
func (em *Manager) Trigger(name string, params map[string]any) {
	em.Fire(name, params)
}

// AsyncTrriger event by 'go' keywords
func (em *Manager) AsyncTrigger(name string, params map[string]any) {
	go em.Fire(name, params)
}

// Fire handlers by name
func (em *Manager) Fire(name string, params map[string]any) {
	listenerList, ok := em.eventListeners[name]
	if !ok {
		return
	}
	// call event handlers

	var originHandler = make([]EventHandler, 0)
	var next *list.Element
	for ele := listenerList.Front(); ele != nil; ele = next {
		next = ele.Next()
		listener := ele.Value.(Listener)
		// Remove this listener before registering the event in handler again.
		if listener.autoRemove {
			listenerList.Remove(ele)
		}

		originHandler = append(originHandler, listener.handler)
	}

	// fix deal with origin handler later, because inner handler logic may push new callback into listenerHandler
	for _, handler := range originHandler {
		handler(params)
	}
}

// GetEventHandlers get eventListeners and eventListeners by name
func (em *Manager) GetEventListeners(name string) (es *list.List) {
	es = em.eventListeners[name]
	return
}

// ClearEventListeners clear listenerList by event name
func (em *Manager) RemoveEventListener(name string, listener *list.Element) {
	listenerList, ok := em.eventListeners[name]
	if ok {
		if listener == nil {
			return
		}
		listenerList.Remove(listener)
	}
}

// ClearEventListeners clear listenerList by event name
func (em *Manager) ClearEventListeners(name string) bool {
	_, ok := em.eventListeners[name]
	if ok {
		delete(em.eventListeners, name)
	}
	return ok
}

// Clear all eventListeners info.
func (em *Manager) Clear() {
	em.eventListeners = make(map[string]*list.List)
}
