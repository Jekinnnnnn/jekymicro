package session

import (
	"sync"
	"testing"
)

func TestStateMachine_Transition(t *testing.T) {
	sm := NewStateMachine()
	epoch, ok := sm.Transition(StatusInit, StatusListening)
	if !ok {
		t.Fatal("expected transition to succeed")
	}
	if epoch == 0 {
		t.Fatal("expected non-zero epoch")
	}
	if sm.Status() != StatusListening {
		t.Fatalf("expected Listening, got %v", sm.Status())
	}
	if sm.Epoch() != epoch {
		t.Fatal("epoch mismatch")
	}
	_, ok = sm.Transition(StatusInit, StatusClosing)
	if ok {
		t.Fatal("expected stale transition to fail")
	}
}

func TestStateMachine_Force(t *testing.T) {
	sm := NewStateMachine()
	sm.Transition(StatusInit, StatusListening)
	old, _ := sm.Force(StatusClosing)
	if old != StatusListening {
		t.Fatalf("expected old Listening, got %v", old)
	}
	if sm.Status() != StatusClosing {
		t.Fatalf("expected Closing, got %v", sm.Status())
	}
}

func TestStateMachine_ConcurrentTransition(t *testing.T) {
	sm := NewStateMachine()
	var wg sync.WaitGroup
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			sm.Transition(StatusInit, StatusListening)
		}()
	}
	wg.Wait()
	if sm.Status() != StatusListening {
		t.Fatalf("expected Listening, got %v", sm.Status())
	}
}

func TestStateMachine_SleepBumpsEpoch(t *testing.T) {
	sm := NewStateMachine()
	before := sm.Epoch()
	if _, ok := sm.Transition(StatusInit, StatusSleep); !ok {
		t.Fatal("expected sleep transition")
	}
	if sm.Epoch() != before+1 {
		t.Fatalf("expected epoch to bump by 1, got %d", sm.Epoch())
	}
}
