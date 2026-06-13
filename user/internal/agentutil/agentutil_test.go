package agentutil

import (
	"context"
	"net"
	"testing"
	"time"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/session"
)

// fakeConn is a minimal net.Conn for testing.
type fakeConn struct{}

func (fakeConn) Read(b []byte) (int, error)                  { return 0, nil }
func (fakeConn) Write(b []byte) (int, error)                 { return len(b), nil }
func (fakeConn) Close() error                                { return nil }
func (fakeConn) LocalAddr() net.Addr                         { return nil }
func (fakeConn) RemoteAddr() net.Addr                        { return nil }
func (fakeConn) SetDeadline(t time.Time) error               { return nil }
func (fakeConn) SetReadDeadline(t time.Time) error           { return nil }
func (fakeConn) SetWriteDeadline(t time.Time) error          { return nil }

// fakeSession is a non-DefaultSession implementation of interfaces.Session.
type fakeSession struct {
	data map[string]interface{}
}

var _ interfaces.Session = (*fakeSession)(nil)

func newFakeSession() *fakeSession {
	return &fakeSession{data: make(map[string]interface{})}
}

func (a *fakeSession) UID() uint64                                  { return 0 }
func (a *fakeSession) UserID() string                               { return "" }
func (a *fakeSession) Conn() net.Conn                               { return fakeConn{} }
func (a *fakeSession) Send(ctx context.Context, base *protocol.Base) error { return nil }
func (a *fakeSession) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	return nil, nil
}
func (a *fakeSession) GetData(key string) interface{} { return a.data[key] }
func (a *fakeSession) SetData(key string, val interface{}) {
	a.data[key] = val
}
func (a *fakeSession) Close() error { return nil }

func TestAsDefaultSession_WithDefaultSession(t *testing.T) {
	ds := session.New(fakeConn{}, nil, "")
	got, ok := AsDefaultSession(ds)
	if !ok {
		t.Fatal("expected *DefaultSession to be recognized")
	}
	if got != ds {
		t.Fatal("expected the same *DefaultSession pointer")
	}
}

func TestAsDefaultSession_WithFakeSession(t *testing.T) {
	_, ok := AsDefaultSession(newFakeSession())
	if ok {
		t.Fatal("expected fakeSession not to be *DefaultSession")
	}
}

func TestTypedStringHelpers(t *testing.T) {
	a := newFakeSession()
	if GetString(a, "k") != "" {
		t.Fatal("expected empty string for missing key")
	}
	SetString(a, "k", "hello")
	if GetString(a, "k") != "hello" {
		t.Fatalf("expected 'hello', got %q", GetString(a, "k"))
	}
}

func TestTypedIntHelpers(t *testing.T) {
	a := newFakeSession()
	if GetInt(a, "k") != 0 {
		t.Fatal("expected 0 for missing key")
	}
	SetInt(a, "k", 42)
	if GetInt(a, "k") != 42 {
		t.Fatalf("expected 42, got %d", GetInt(a, "k"))
	}
}

func TestTypedBytesHelpers(t *testing.T) {
	a := newFakeSession()
	if GetBytes(a, "k") != nil {
		t.Fatal("expected nil for missing key")
	}
	SetBytes(a, "k", []byte("payload"))
	if string(GetBytes(a, "k")) != "payload" {
		t.Fatalf("expected payload, got %q", GetBytes(a, "k"))
	}
}

func TestTypedBoolHelpers(t *testing.T) {
	a := newFakeSession()
	if GetBool(a, "k") {
		t.Fatal("expected false for missing key")
	}
	SetBool(a, "k", true)
	if !GetBool(a, "k") {
		t.Fatal("expected true")
	}
}
