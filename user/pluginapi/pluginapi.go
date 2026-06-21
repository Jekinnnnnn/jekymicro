// Package pluginapi defines the minimal shared contract between jekymicro and
// runtime-loaded Go plugins. It intentionally lives in its own package so that
// plugins can depend only on small, stable types instead of pulling in the
// entire user package.
package pluginapi

import "github.com/jekymicro/jekymicro/protocol"

// Agent is kept for plugin backward-compat.
type Agent interface {
	UID() uint64
	UserID() string
	Send(base *protocol.Base) error
}

type CSProtoHandler func(agent Agent, base *protocol.Base) error
type SSProtoHandler func(agent Agent, base *protocol.Base) error
type ForwardProtoHandler func(agent Agent, base *protocol.Base) error

// CyclicHandler is called once per second for every active session.
type CyclicHandler func(agent Agent) error

// Registrar is the host-side object passed into a plugin. It allows the plugin
// to replace handlers at runtime. Each Replace* call overwrites the previous
// handler for the same MsgId, keeping only the latest replacement.
type Registrar interface {
	ReplaceCS(msgId uint32, h CSProtoHandler)
	ReplaceSS(msgId uint32, h SSProtoHandler)
	ReplaceForward(msgId uint32, h ForwardProtoHandler)
	ReplaceCyclic(id uint32, h CyclicHandler)
}
