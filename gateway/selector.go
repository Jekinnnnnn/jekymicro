package gateway

import (
	"fmt"
	"math/rand"
	"sort"
	"strconv"
	"time"

	"github.com/asim/go-micro/v3/registry"
)

// NodeScore represents a candidate backend node.
type NodeScore struct {
	Address string
	Weight  float64
	RTT     time.Duration
}

// NodeFilter is an optional predicate used to include/exclude registry nodes
// based on client version or other metadata.
type NodeFilter func(clientVersion string, node *registry.Node) bool

// RTTSelectorOptions configures the RTT-aware selector.
type RTTSelectorOptions struct {
	// AddressKey is the node metadata key that holds the backend address.
	// Defaults to "kcp" to match cattie conventions.
	AddressKey string
	// WeightKey is the node metadata key that holds the node weight.
	// Defaults to "Weight".
	WeightKey string
	// Timeout is the base timeout used for overload dropping. Defaults to 3s.
	Timeout time.Duration
	// Threshold multiplied by Timeout defines the soft drop threshold.
	// Defaults to 1.0.
	Threshold float64
	// DefaultRTT is used for newly discovered nodes. Defaults to 30ms.
	DefaultRTT time.Duration
	// SoftDrop enables probabilistic dropping when overloaded.
	// When true and a node exceeds the threshold, it is kept with probability
	// 1 - threshold; otherwise it is skipped deterministically.
	SoftDrop bool
	// VersionFilter is an optional predicate. Only nodes that pass are considered.
	VersionFilter NodeFilter
}

func (o *RTTSelectorOptions) withDefaults() *RTTSelectorOptions {
	if o == nil {
		o = &RTTSelectorOptions{}
	}
	if o.AddressKey == "" {
		o.AddressKey = "kcp"
	}
	if o.WeightKey == "" {
		o.WeightKey = "Weight"
	}
	if o.Timeout <= 0 {
		o.Timeout = 3 * time.Second
	}
	if o.Threshold <= 0 {
		o.Threshold = 1.0
	}
	if o.DefaultRTT <= 0 {
		o.DefaultRTT = 30 * time.Millisecond
	}
	return o
}

// RTTSelector selects a User service backend address from registry nodes using
// RTT + weight sorting.
type RTTSelector struct {
	reg     registry.Registry
	limiter *RateLimiter
	opts    *RTTSelectorOptions
}

// NewRTTSelector creates a selector backed by a go-micro registry and a rate
// limiter. Either argument may be nil for testing; Select will return an error
// when it needs them and they are absent.
func NewRTTSelector(reg registry.Registry, limiter *RateLimiter, opts *RTTSelectorOptions) *RTTSelector {
	return &RTTSelector{
		reg:     reg,
		limiter: limiter,
		opts:    opts.withDefaults(),
	}
}

// Select returns the best backend address for the given service and client version.
func (s *RTTSelector) Select(serviceName, clientVersion string) (string, error) {
	if s.reg == nil {
		return "", fmt.Errorf("gateway: RTTSelector has no registry")
	}
	if s.limiter == nil {
		return "", fmt.Errorf("gateway: RTTSelector has no rate limiter")
	}

	services, err := s.reg.GetService(serviceName)
	if err != nil {
		return "", err
	}

	tracked := s.limiter.AllServices()
	var nodes []NodeScore

	for _, svc := range services {
		for _, node := range svc.Nodes {
			addr := node.Metadata[s.opts.AddressKey]
			if addr == "" {
				continue
			}
			if s.opts.VersionFilter != nil && !s.opts.VersionFilter(clientVersion, node) {
				continue
			}

			weight, _ := strconv.ParseFloat(node.Metadata[s.opts.WeightKey], 64)
			if weight <= 0 {
				weight = 1
			}

			var rtt time.Duration
			if _, ok := tracked[addr]; ok {
				delete(tracked, addr)
				rtt = s.limiter.AverageRTT(addr)
				if s.limiter.ShouldDrop(addr, s.opts.Timeout, s.opts.Threshold) {
					if s.opts.SoftDrop {
						rate := float64(rand.Int63n(101)) / 100.0
						if rate > s.opts.Threshold {
							continue
						}
					} else {
						continue
					}
				}
			} else {
				rtt = s.opts.DefaultRTT
				s.limiter.AddRTT(addr, rtt)
			}

			nodes = append(nodes, NodeScore{
				Address: addr,
				Weight:  weight,
				RTT:     rtt,
			})
		}
	}

	// Remove stale addresses that are no longer in the registry.
	for addr := range tracked {
		s.limiter.DelService(addr)
	}

	if len(nodes) == 0 {
		return "", fmt.Errorf("gateway: no available backend for %s", serviceName)
	}

	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].RTT == nodes[j].RTT {
			return nodes[i].Weight > nodes[j].Weight
		}
		return nodes[i].RTT < nodes[j].RTT
	})
	return nodes[0].Address, nil
}
