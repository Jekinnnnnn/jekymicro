package grpc

import (
	"github.com/asim/go-micro/v3/server"
)

// CommonHandler provides the default control-plane handlers
// (StopServer, Healthy, SyncConfigUpdate, NotifyConfigServerStart).
// Framework users can embed or replace this with their own proto-generated implementation.
type CommonHandler struct{}

// Register registers the common handler on the given server.
// Because the framework is proto-agnostic, this is a no-op placeholder.
// Users should use app.WithHandler(RegisterCommonHandler, commonHandler) instead.
func (h *CommonHandler) Register(s server.Server) error {
	return nil
}
