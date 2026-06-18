package gateway

import (
	"sync"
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

func TestRateLimiter_ConcurrentAddAverage(t *testing.T) {
	rl := NewRateLimiter()
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			addr := "u"
			if id%2 == 0 {
				addr = "v"
			}
			for j := 0; j < 100; j++ {
				rl.AddRTT(addr, time.Duration(j)*time.Millisecond)
				_ = rl.AverageRTT(addr)
				if j == 50 {
					rl.DelService(addr)
				}
			}
		}(i)
	}
	wg.Wait()

	// After concurrent adds, the tracker should still be queryable and the
	// services that were added back should have a non-zero average.
	if !rl.HasService("u") || !rl.HasService("v") {
		t.Fatal("expected both services to exist after concurrent adds")
	}
	for _, addr := range []string{"u", "v"} {
		avg := rl.AverageRTT(addr)
		if avg <= 0 || avg >= 100*time.Millisecond {
			t.Fatalf("average for %s out of expected range: %v", addr, avg)
		}
	}
}

func TestRateLimiter_CircularBuffer(t *testing.T) {
	rl := NewRateLimiter()
	// Push more than 100 samples and ensure the oldest are overwritten.
	// The newest 100 samples are 50..149ms, so the average should be well
	// above 0 and dominated by the newer high values.
	for i := 0; i < 150; i++ {
		rl.AddRTT("c", time.Duration(i)*time.Millisecond)
	}
	avg := rl.AverageRTT("c")
	if avg == 0 {
		t.Fatal("expected non-zero average after overflow")
	}
	// With only the newest 100 samples (50..149ms), the weighted average
	// should be greater than 50ms.
	if avg <= 50*time.Millisecond {
		t.Fatalf("expected average to reflect newer samples, got %v", avg)
	}
}
