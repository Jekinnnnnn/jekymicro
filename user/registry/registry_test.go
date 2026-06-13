package registry

import (
	"context"
	"errors"
	"net"
	"testing"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
)

type fakeSession struct{}

func (fakeSession) UID() uint64 { return 0 }
func (fakeSession) UserID() string { return "" }
func (fakeSession) Conn() net.Conn { return nil }
func (fakeSession) Send(ctx context.Context, base *protocol.Base) error { return nil }
func (fakeSession) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	return nil, nil
}
func (fakeSession) GetData(key string) interface{} { return nil }
func (fakeSession) SetData(key string, val interface{}) {}
func (fakeSession) Close() error { return nil }

func TestRegistry_DispatchPrecedence(t *testing.T) {
	r := New()
	called := ""
	r.RegisterCS(1, func(interfaces.Session, *protocol.Base) error { called = "cs"; return nil })
	r.RegisterSS(1, func(interfaces.Session, *protocol.Base) error { called = "ss"; return nil })
	r.RegisterForward(1, func(interfaces.Session, *protocol.Base) error { called = "forward"; return nil })
	err := r.Dispatch(fakeSession{}, &protocol.Base{MsgId: 1})
	if err != nil {
		t.Fatal(err)
	}
	if called != "forward" {
		t.Fatalf("expected forward precedence, got %s", called)
	}
}

func TestRegistry_DispatchUnknown(t *testing.T) {
	r := New()
	err := r.Dispatch(fakeSession{}, &protocol.Base{MsgId: 999})
	if err == nil {
		t.Fatal("expected error for unknown msg")
	}
}

func TestRegistry_Replace(t *testing.T) {
	r := New()
	r.RegisterCS(1, func(interfaces.Session, *protocol.Base) error { return errors.New("old") })
	r.ReplaceCS(1, func(interfaces.Session, *protocol.Base) error { return nil })
	err := r.Dispatch(fakeSession{}, &protocol.Base{MsgId: 1})
	if err != nil {
		t.Fatal(err)
	}
}
