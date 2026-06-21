package main

import (
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/pluginapi"
)

// PluginRegister is the entry point for the user Forward plugin example.
func PluginRegister(reg pluginapi.Registrar) {
	reg.ReplaceForward(3001, func(agent pluginapi.Agent, base *protocol.Base) error {
		// Forward handlers typically route or relay messages.
		return nil
	})
}

func main() {}
