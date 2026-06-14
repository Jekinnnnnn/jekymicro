package registry

import (
	"errors"
	"testing"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/internal/testutil"
)

func TestRegistry_DispatchPrecedence(t *testing.T) {
	r := New()
	called := ""
	r.RegisterCS(1, func(interfaces.Session, *protocol.Base) error { called = "cs"; return nil })
	r.RegisterSS(1, func(interfaces.Session, *protocol.Base) error { called = "ss"; return nil })
	r.RegisterForward(1, func(interfaces.Session, *protocol.Base) error { called = "forward"; return nil })
	err := r.Dispatch(testutil.NewFakeSession(), &protocol.Base{MsgId: 1})
	if err != nil {
		t.Fatal(err)
	}
	if called != "forward" {
		t.Fatalf("expected forward precedence, got %s", called)
	}
}

func TestRegistry_DispatchUnknown(t *testing.T) {
	r := New()
	err := r.Dispatch(testutil.NewFakeSession(), &protocol.Base{MsgId: 999})
	if err == nil {
		t.Fatal("expected error for unknown msg")
	}
}

func TestRegistry_RegisterOverwrites(t *testing.T) {
	r := New()
	r.RegisterCS(1, func(interfaces.Session, *protocol.Base) error { return errors.New("old") })
	r.RegisterCS(1, func(interfaces.Session, *protocol.Base) error { return nil })
	err := r.Dispatch(testutil.NewFakeSession(), &protocol.Base{MsgId: 1})
	if err != nil {
		t.Fatal(err)
	}
}
