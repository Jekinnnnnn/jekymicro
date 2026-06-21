package main

import "github.com/jekymicro/jekymicro/user/pluginapi"

// PluginRegister is the entry point for the user Cyclic plugin example.
func PluginRegister(reg pluginapi.Registrar) {
	reg.ReplaceCyclic(1, func(agent pluginapi.Agent) error {
		// Cyclic handlers are invoked once per second for every active session.
		return nil
	})
}

func main() {}
