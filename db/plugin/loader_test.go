package plugin

import (
	"testing"

	"github.com/jekymicro/jekymicro/db"
)

type fakeRouter struct {
	handlers map[uint32]db.QueryHandler
}

func newFakeRouter() *fakeRouter {
	return &fakeRouter{handlers: make(map[uint32]db.QueryHandler)}
}

func (r *fakeRouter) Register(queryType uint32, handler db.QueryHandler) {
	r.handlers[queryType] = handler
}

func (r *fakeRouter) BlockQuery(queryType uint32, args []byte) ([]byte, error) {
	h, ok := r.handlers[queryType]
	if !ok {
		return nil, nil
	}
	return h(args)
}

func (r *fakeRouter) AsyncQuery(queryType uint32, args []byte) error {
	_, err := r.BlockQuery(queryType, args)
	return err
}

func TestPluginRegistrar_ReplaceQuery(t *testing.T) {
	router := newFakeRouter()
	pr := &pluginRegistrar{router: router}

	pr.ReplaceQuery(7, func(queryType uint32, args []byte) ([]byte, error) {
		if queryType != 7 {
			t.Fatalf("expected queryType 7, got %d", queryType)
		}
		return append([]byte("echo:"), args...), nil
	})

	result, err := router.BlockQuery(7, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "echo:hello" {
		t.Fatalf("unexpected result: %s", result)
	}
}

func TestPluginRegistrar_OverrideBuiltIn(t *testing.T) {
	router := newFakeRouter()
	router.Register(1, func(args []byte) ([]byte, error) {
		return []byte("builtin"), nil
	})

	pr := &pluginRegistrar{router: router}
	pr.ReplaceQuery(1, func(queryType uint32, args []byte) ([]byte, error) {
		return []byte("plugin"), nil
	})

	result, err := router.BlockQuery(1, nil)
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "plugin" {
		t.Fatalf("expected plugin override, got %s", result)
	}
}

var _ db.QueryRouter = (*fakeRouter)(nil)
