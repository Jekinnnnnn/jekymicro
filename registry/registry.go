package registry

import "github.com/asim/go-micro/v3/registry"

// Registry is a generic service discovery abstraction.
// Framework users can inject Nacos, Consul, etcd, or custom implementations.
type Registry interface {
	registry.Registry
}

// NodeFilter is a generic node filter abstraction.
type NodeFilter = registry.Node
