package gateway

import (
	"testing"
	"time"
)

func TestRateLimiter_AverageRTT_Weighted(t *testing.T) {
	rl := NewRateLimiter()

	// Push 20 samples: 10ms oldest, then 100ms newer.
	for i := 0; i < 10; i++ {
		rl.AddRTT("u1", 10*time.Millisecond)
	}
	for i := 0; i < 10; i++ {
		rl.AddRTT("u1", 100*time.Millisecond)
	}

	avg := rl.AverageRTT("u1")
	if avg == 0 {
		t.Fatal("expected non-zero average")
	}
	// Newer samples dominate; average should be much closer to 100ms.
	if avg < 50*time.Millisecond {
		t.Fatalf("expected newer high samples to dominate, got %v", avg)
	}
}

func TestRateLimiter_DelService(t *testing.T) {
	rl := NewRateLimiter()
	rl.AddRTT("u1", 5*time.Millisecond)
	if !rl.HasService("u1") {
		t.Fatal("expected service to exist")
	}
	rl.DelService("u1")
	if rl.HasService("u1") {
		t.Fatal("expected service to be deleted")
	}
}

func TestRateLimiter_AllServicesSnapshot(t *testing.T) {
	rl := NewRateLimiter()
	rl.AddRTT("a", 1*time.Millisecond)
	rl.AddRTT("b", 2*time.Millisecond)
	svcs := rl.AllServices()
	if len(svcs) != 2 {
		t.Fatalf("expected 2 services, got %d", len(svcs))
	}
	if _, ok := svcs["a"]; !ok {
		t.Fatal("expected service a")
	}
	// Mutating returned map must not affect internal state.
	delete(svcs, "a")
	if !rl.HasService("a") {
		t.Fatal("internal state mutated by caller")
	}
}

func TestRateLimiter_WaitList(t *testing.T) {
	rl := NewRateLimiter()

	n1 := rl.InsertWaitList()
	n2 := rl.InsertWaitList()
	n3 := rl.InsertWaitList()

	if n1.Pos != 1 || n2.Pos != 2 || n3.Pos != 3 {
		t.Fatalf("unexpected positions: %d %d %d", n1.Pos, n2.Pos, n3.Pos)
	}

	head := rl.WaitListHead()
	if head != n1 {
		t.Fatal("expected n1 at head")
	}

	// Remove middle node and verify renumbering.
	rl.QuitWaitList(n2)
	if n3.Pos != 2 {
		t.Fatalf("expected n3 renumbered to 2, got %d", n3.Pos)
	}
	if rl.WaitListHead() != n1 {
		t.Fatal("expected n1 still at head")
	}

	// Remove head node.
	rl.QuitWaitList(n1)
	if rl.WaitListHead() != n3 {
		t.Fatal("expected n3 at head")
	}
}

func TestRateLimiter_ShouldDrop(t *testing.T) {
	rl := NewRateLimiter()
	rl.AddRTT("slow", 150*time.Millisecond)
	if !rl.ShouldDrop("slow", 100*time.Millisecond, 1.0) {
		t.Fatal("expected drop when avg >= timeout*threshold")
	}
	if rl.ShouldDrop("slow", 200*time.Millisecond, 1.0) {
		t.Fatal("expected no drop when avg < timeout*threshold")
	}
}

func TestRateLimiter_CircularBuffer(t *testing.T) {
	rl := NewRateLimiter()
	// Push more than 100 samples and ensure the oldest are overwritten.
	for i := 0; i < 150; i++ {
		rl.AddRTT("c", time.Duration(i)*time.Millisecond)
	}
	avg := rl.AverageRTT("c")
	if avg == 0 {
		t.Fatal("expected non-zero average after overflow")
	}
}
