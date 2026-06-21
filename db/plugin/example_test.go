package plugin

import (
	"testing"

	"github.com/jekymicro/jekymicro/db"
)

// TestExampleDBPlugin_QueryHandler verifies that a DB query plugin handler
// can be registered through the plugin registrar and invoked via the host
// query router.
func TestExampleDBPlugin_QueryHandler(t *testing.T) {
	router := newFakeRouter()
	pr := &pluginRegistrar{router: router}

	pr.ReplaceQuery(100, func(queryType uint32, args []byte) ([]byte, error) {
		return append([]byte("plugin:"), args...), nil
	})

	result, err := router.BlockQuery(100, []byte("hello"))
	if err != nil {
		t.Fatal(err)
	}
	if string(result) != "plugin:hello" {
		t.Fatalf("unexpected result: %s", result)
	}
}

var _ db.QueryRouter = (*fakeRouter)(nil)
