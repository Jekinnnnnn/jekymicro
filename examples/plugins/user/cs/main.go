package main

import (
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/pluginapi"
)

// PluginRegister is the entry point for the user CS plugin example.
func PluginRegister(reg pluginapi.Registrar) {
	reg.ReplaceCS(1001, func(agent pluginapi.Agent, base *protocol.Base) error {
		return agent.Send(&protocol.Base{
			MsgId:  base.MsgId,
			Seq:    base.Seq,
			Buffer: append([]byte("plugin-cs:"), base.Buffer...),
		})
	})
}

func main() {}
