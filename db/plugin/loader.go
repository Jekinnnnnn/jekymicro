package plugin

import (
	"errors"
	"plugin"

	"github.com/jekymicro/jekymicro/db"
	"github.com/jekymicro/jekymicro/db/pluginapi"
)

// Load opens a Go plugin at path and registers its handlers with router.
func Load(path string, router db.QueryRouter) error {
	p, err := plugin.Open(path)
	if err != nil {
		return err
	}
	sym, err := p.Lookup("DBPluginRegister")
	if err != nil {
		return err
	}
	register, ok := sym.(func(pluginapi.Registrar))
	if !ok {
		return errors.New("DBPluginRegister has wrong signature")
	}
	register(&pluginRegistrar{router: router})
	return nil
}

// pluginRegistrar adapts the pluginapi.Registrar contract to the host
// db.QueryRouter.
type pluginRegistrar struct {
	router db.QueryRouter
}

var _ pluginapi.Registrar = (*pluginRegistrar)(nil)

func (p *pluginRegistrar) ReplaceQuery(queryType uint32, h pluginapi.DBQueryHandler) {
	p.router.Register(queryType, adaptHandler(queryType, h))
}

func adaptHandler(queryType uint32, h pluginapi.DBQueryHandler) db.QueryHandler {
	return func(args []byte) ([]byte, error) {
		return h(queryType, args)
	}
}
