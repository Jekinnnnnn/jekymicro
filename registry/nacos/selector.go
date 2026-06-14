package nacos

import (
	"math/rand"
	"strconv"

	"github.com/jekymicro/jekymicro/config"

	"github.com/asim/go-micro/v3/registry"
	"github.com/asim/go-micro/v3/selector"
)

// CanCallTargetService checks whether a discovered service node is callable.
func CanCallTargetService(svc *registry.Service, callLimit map[string]config.ServiceConfig) bool {
	nodeType := svc.Metadata["type"]
	if nodeType == "" {
		return false
	}
	return IsServiceTypeAndVersionMatch(nodeType, svc.Version, callLimit)
}

// NewVersionStrategy returns a selector strategy that filters by version/type
// and performs weighted random selection across eligible nodes.
func NewVersionStrategy(srvCallCfg map[string]config.ServiceConfig) selector.Strategy {
	return func(services []*registry.Service) selector.Next {
		nodes := make([]*registry.Node, 0, len(services))
		weights := make([]float64, 0, len(services))
		sum := float64(0)

		for _, svc := range services {
			if !CanCallTargetService(svc, srvCallCfg) {
				continue
			}
			weight, err := strconv.ParseFloat(svc.Metadata["Weight"], 64)
			if err != nil {
				continue
			}
			sum += weight
			nodes = append(nodes, svc.Nodes...)
			weights = append(weights, sum)
		}

		return func() (*registry.Node, error) {
			nodeCnt := len(nodes)
			if nodeCnt == 0 {
				return nil, selector.ErrNoneAvailable
			}

			rate := rand.Float64() * sum
			low, high := 0, nodeCnt-1
			for low <= high {
				mid := (low + high) / 2
				if weights[mid] < rate {
					low = mid + 1
				} else if weights[mid] > rate {
					high = mid - 1
				} else {
					break
				}
			}
			return nodes[low], nil
		}
	}
}

// FilterNodeByIP returns a selector filter that pins to a specific node IP.
func FilterNodeByIP(addr string) selector.Filter {
	return func(services []*registry.Service) []*registry.Service {
		if addr == "" {
			return services
		}
		var result []*registry.Service
		for _, svc := range services {
			for _, node := range svc.Nodes {
				if node.Address == addr {
					result = append(result, &registry.Service{
						Name:      svc.Name,
						Version:   svc.Version,
						Metadata:  svc.Metadata,
						Endpoints: svc.Endpoints,
						Nodes:     []*registry.Node{node},
					})
					break
				}
			}
		}
		return result
	}
}

// FilterNodeByMetadata returns a selector filter that matches a metadata key/value.
func FilterNodeByMetadata(key, value string) selector.Filter {
	return func(services []*registry.Service) []*registry.Service {
		if key == "" {
			return services
		}
		var result []*registry.Service
		for _, svc := range services {
			for _, node := range svc.Nodes {
				if node.Metadata != nil && node.Metadata[key] == value {
					result = append(result, &registry.Service{
						Name:      svc.Name,
						Version:   svc.Version,
						Metadata:  svc.Metadata,
						Endpoints: svc.Endpoints,
						Nodes:     []*registry.Node{node},
					})
					break
				}
			}
		}
		return result
	}
}
