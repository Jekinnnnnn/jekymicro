package gateway

import (
	"math/rand"
	"testing"
	"time"

	"github.com/asim/go-micro/v3/registry"
)

type mockRegistry struct {
	services []*registry.Service
}

func (m *mockRegistry) Init(...registry.Option) error                                    { return nil }
func (m *mockRegistry) Options() registry.Options                                        { return registry.Options{} }
func (m *mockRegistry) Register(*registry.Service, ...registry.RegisterOption) error     { return nil }
func (m *mockRegistry) Deregister(*registry.Service, ...registry.DeregisterOption) error { return nil }
func (m *mockRegistry) GetService(string, ...registry.GetOption) ([]*registry.Service, error) {
	return m.services, nil
}
func (m *mockRegistry) ListServices(...registry.ListOption) ([]*registry.Service, error) {
	return nil, nil
}
func (m *mockRegistry) Watch(...registry.WatchOption) (registry.Watcher, error) { return nil, nil }
func (m *mockRegistry) String() string                                          { return "mock" }

func TestRTTSelector_Select_BestRTT(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000", "Weight": "10"}},
					{Address: "10.0.0.2:1000", Metadata: map[string]string{"kcp": "10.0.0.2:2000", "Weight": "5"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	rl.AddRTT("10.0.0.1:2000", 100*time.Millisecond)
	rl.AddRTT("10.0.0.2:2000", 10*time.Millisecond)

	sel := NewRTTSelector(reg, rl, nil)
	addr, err := sel.Select("user", "1.0.0")
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if addr != "10.0.0.2:2000" {
		t.Fatalf("expected lowest-RTT node, got %s", addr)
	}
}

func TestRTTSelector_Select_SameRTT_HigherWeight(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000", "Weight": "1"}},
					{Address: "10.0.0.2:1000", Metadata: map[string]string{"kcp": "10.0.0.2:2000", "Weight": "10"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	rl.AddRTT("10.0.0.1:2000", 50*time.Millisecond)
	rl.AddRTT("10.0.0.2:2000", 50*time.Millisecond)

	sel := NewRTTSelector(reg, rl, nil)
	addr, err := sel.Select("user", "1.0.0")
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if addr != "10.0.0.2:2000" {
		t.Fatalf("expected higher-weight node, got %s", addr)
	}
}

func TestRTTSelector_Select_VersionFilter(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000", "serve_low": "1.0.0", "serve_high": "1.9.9"}},
					{Address: "10.0.0.2:1000", Metadata: map[string]string{"kcp": "10.0.0.2:2000", "serve_low": "2.0.0", "serve_high": "2.9.9"}},
				},
			},
		},
	}

	filter := func(v string, n *registry.Node) bool {
		return v == n.Metadata["serve_low"]
	}

	rl := NewRateLimiter()
	sel := NewRTTSelector(reg, rl, &RTTSelectorOptions{VersionFilter: filter})
	addr, err := sel.Select("user", "2.0.0")
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if addr != "10.0.0.2:2000" {
		t.Fatalf("expected v2 node, got %s", addr)
	}
}

func TestRTTSelector_Select_NoKCPMetadata(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"Weight": "10"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	sel := NewRTTSelector(reg, rl, nil)
	_, err := sel.Select("user", "1.0.0")
	if err == nil {
		t.Fatal("expected error when no node has kcp metadata")
	}
}

func TestRTTSelector_StaleCleanup(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	rl.AddRTT("10.0.0.1:2000", 10*time.Millisecond)
	rl.AddRTT("stale", 20*time.Millisecond)

	sel := NewRTTSelector(reg, rl, nil)
	_, err := sel.Select("user", "1.0.0")
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if rl.HasService("stale") {
		t.Fatal("expected stale service to be cleaned up")
	}
}

func TestRTTSelector_NoRegistry(t *testing.T) {
	sel := NewRTTSelector(nil, NewRateLimiter(), nil)
	_, err := sel.Select("user", "1.0.0")
	if err == nil {
		t.Fatal("expected error without registry")
	}
}

func TestRTTSelector_LoadBalancingSameWeight(t *testing.T) {
	rand.Seed(1) // deterministic for the test

	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000", "Weight": "5"}},
					{Address: "10.0.0.2:1000", Metadata: map[string]string{"kcp": "10.0.0.2:2000", "Weight": "5"}},
					{Address: "10.0.0.3:1000", Metadata: map[string]string{"kcp": "10.0.0.3:2000", "Weight": "5"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	for _, addr := range []string{"10.0.0.1:2000", "10.0.0.2:2000", "10.0.0.3:2000"} {
		rl.AddRTT(addr, 50*time.Millisecond)
	}

	sel := NewRTTSelector(reg, rl, nil)
	hits := make(map[string]int)
	for i := 0; i < 300; i++ {
		addr, err := sel.Select("user", "1.0.0")
		if err != nil {
			t.Fatalf("select failed: %v", err)
		}
		hits[addr]++
	}

	for addr, n := range hits {
		if n == 300 {
			t.Fatalf("node %s was selected every time; expected load balancing", addr)
		}
	}
}

func TestRTTSelector_NoSideEffectForNewNodes(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000", "Weight": "5"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	sel := NewRTTSelector(reg, rl, nil)
	_, err := sel.Select("user", "1.0.0")
	if err != nil {
		t.Fatalf("select failed: %v", err)
	}
	if rl.HasService("10.0.0.1:2000") {
		t.Fatal("selecting a new node should not mutate the limiter")
	}
}

func TestRTTSelector_SoftDropSemantics(t *testing.T) {
	reg := &mockRegistry{
		services: []*registry.Service{
			{
				Name: "user",
				Nodes: []*registry.Node{
					{Address: "10.0.0.1:1000", Metadata: map[string]string{"kcp": "10.0.0.1:2000", "Weight": "5"}},
				},
			},
		},
	}

	rl := NewRateLimiter()
	rl.AddRTT("10.0.0.1:2000", 150*time.Millisecond)

	// Deterministic drop: SoftDrop=false and RTT > timeout*threshold.
	sel := NewRTTSelector(reg, rl, &RTTSelectorOptions{Timeout: 100 * time.Millisecond, Threshold: 1.0, SoftDrop: false})
	_, err := sel.Select("user", "1.0.0")
	if err == nil {
		t.Fatal("expected overloaded node to be dropped deterministically")
	}

	// Soft drop with threshold=1.0 means keep probability 1.0, so the node
	// should still be selected.
	sel = NewRTTSelector(reg, rl, &RTTSelectorOptions{Timeout: 100 * time.Millisecond, Threshold: 1.0, SoftDrop: true})
	addr, err := sel.Select("user", "1.0.0")
	if err != nil {
		t.Fatalf("expected overloaded node to be kept with soft threshold=1.0: %v", err)
	}
	if addr != "10.0.0.1:2000" {
		t.Fatalf("expected overloaded node, got %s", addr)
	}
}

func TestRTTSelector_NoLimiter(t *testing.T) {
	reg := &mockRegistry{}
	sel := NewRTTSelector(reg, nil, nil)
	_, err := sel.Select("user", "1.0.0")
	if err == nil {
		t.Fatal("expected error without rate limiter")
	}
}
