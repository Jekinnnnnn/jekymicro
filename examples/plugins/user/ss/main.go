package main

import (
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/pluginapi"
)

// PluginRegister is the entry point for the user SS plugin example.
func PluginRegister(reg pluginapi.Registrar) {
	reg.ReplaceSS(2001, func(agent pluginapi.Agent, base *protocol.Base) error {
		// SS handlers typically process server-to-server messages.
		return nil
	})
}

func main() {}
