package main

import (
	"context"
	"log"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user"
	"github.com/jekymicro/jekymicro/user/interfaces"
)

const (
	msgIDEcho    = 1001
	msgIDSS      = 2001
	msgIDForward = 3001
	cyclicIDDemo = 1
)

// demoModule registers one handler of each supported type to demonstrate the
// user.Service module extension point.
type demoModule struct{}

func (m *demoModule) Name() string { return "demo" }

func (m *demoModule) Register(svc *user.Service) {
	reg := svc.Registry()

	reg.RegisterCS(msgIDEcho, func(agent interfaces.Session, base *protocol.Base) error {
		log.Printf("[demo] CS msg=%d seq=%d uid=%d", base.MsgId, base.Seq, agent.UID())
		return agent.Send(context.Background(), &protocol.Base{
			MsgId:  base.MsgId,
			Seq:    base.Seq,
			Buffer: append([]byte("echo:"), base.Buffer...),
		})
	})

	reg.RegisterSS(msgIDSS, func(agent interfaces.Session, base *protocol.Base) error {
		log.Printf("[demo] SS msg=%d uid=%d", base.MsgId, agent.UID())
		return nil
	})

	reg.RegisterForward(msgIDForward, func(agent interfaces.Session, base *protocol.Base) error {
		log.Printf("[demo] Forward msg=%d uid=%d", base.MsgId, agent.UID())
		return nil
	})

	reg.RegisterCyclic(cyclicIDDemo, func(ctx context.Context, agent interfaces.Session) error {
		log.Printf("[demo] cyclic tick uid=%d", agent.UID())
		return nil
	})
}
