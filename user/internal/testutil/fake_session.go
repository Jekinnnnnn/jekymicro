package testutil

import (
	"context"
	"net"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
)

// FakeSession is a configurable, in-memory implementation of interfaces.Session
// for unit tests.
type FakeSession struct {
	UIDVal     uint64
	UserIDVal  string
	ConnVal    net.Conn
	Data       map[string]interface{}
	Closed     bool
	SendFunc   func(ctx context.Context, base *protocol.Base) error
	CallDBFunc func(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error)
	CloseFunc  func() error
}

var _ interfaces.Session = (*FakeSession)(nil)

// NewFakeSession creates a FakeSession with an initialized data map.
func NewFakeSession() *FakeSession {
	return &FakeSession{Data: make(map[string]interface{})}
}

func (f *FakeSession) UID() uint64  { return f.UIDVal }
func (f *FakeSession) UserID() string { return f.UserIDVal }
func (f *FakeSession) Conn() net.Conn { return f.ConnVal }

func (f *FakeSession) Send(ctx context.Context, base *protocol.Base) error {
	if f.SendFunc != nil {
		return f.SendFunc(ctx, base)
	}
	return nil
}

func (f *FakeSession) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	if f.CallDBFunc != nil {
		return f.CallDBFunc(ctx, queryType, args, opts...)
	}
	return nil, nil
}

func (f *FakeSession) GetData(key string) interface{} {
	return f.Data[key]
}

func (f *FakeSession) SetData(key string, val interface{}) {
	f.Data[key] = val
}

func (f *FakeSession) Close() error {
	f.Closed = true
	if f.CloseFunc != nil {
		return f.CloseFunc()
	}
	return nil
}
