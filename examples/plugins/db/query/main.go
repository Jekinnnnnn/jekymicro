package main

import "github.com/jekymicro/jekymicro/db/pluginapi"

// DBPluginRegister is the entry point for the DB query plugin example.
func DBPluginRegister(reg pluginapi.Registrar) {
	reg.ReplaceQuery(100, func(queryType uint32, args []byte) ([]byte, error) {
		return append([]byte("plugin-query:"), args...), nil
	})
}

func main() {}
