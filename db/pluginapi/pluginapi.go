// Package pluginapi defines the minimal shared contract between jekymicro and
// runtime-loaded Go plugins for the DB subsystem. It intentionally lives in
// its own package so that plugins can depend only on small, stable types
// instead of pulling in the entire db package.
package pluginapi

// DBQueryHandler is the signature implemented by DB plugins. The queryType is
// passed explicitly so a single function can serve multiple query types.
type DBQueryHandler func(queryType uint32, args []byte) ([]byte, error)

// Registrar is the host-side object passed into a plugin. It allows the plugin
// to replace handlers at runtime. Each ReplaceQuery call overwrites the
// previous handler for the same queryType, keeping only the latest replacement.
type Registrar interface {
	ReplaceQuery(queryType uint32, h DBQueryHandler)
}

// Example plugin implementation:
//
//	package main
//
//	import "github.com/jekymicro/jekymicro/db/pluginapi"
//
//	func DBPluginRegister(reg pluginapi.Registrar) {
//		reg.ReplaceQuery(7, func(queryType uint32, args []byte) ([]byte, error) {
//			return args, nil
//		})
//	}
