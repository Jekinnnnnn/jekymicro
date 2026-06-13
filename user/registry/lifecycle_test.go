package registry

import (
	"errors"
	"testing"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

func TestLifecycleRegistry_BeforeStartError(t *testing.T) {
	lr := NewLifecycle()
	lr.RegisterBeforeStartRealAgent(func(interfaces.Session) error { return errors.New("boom") })
	err := lr.InvokeBeforeStartRealAgent(nil)
	if err == nil || err.Error() != "boom" {
		t.Fatalf("expected boom, got %v", err)
	}
}

func TestLifecycleRegistry_AfterInit(t *testing.T) {
	lr := NewLifecycle()
	called := false
	lr.RegisterAfterInit(func(interfaces.Session) { called = true })
	lr.InvokeAfterInit(nil)
	if !called {
		t.Fatal("expected after init hook to be called")
	}
}

func TestLifecycleRegistry_StopError(t *testing.T) {
	lr := NewLifecycle()
	lr.RegisterBeforeStopRealAgent(func(interfaces.Session) error { return errors.New("stop") })
	err := lr.InvokeBeforeStopRealAgent(nil)
	if err == nil || err.Error() != "stop" {
		t.Fatalf("expected stop, got %v", err)
	}
}
