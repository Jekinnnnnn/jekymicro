package session

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/internal/db"
	usernet "github.com/jekymicro/jekymicro/user/net"
)

// DefaultSession is the concrete session implementation.
type DefaultSession struct {
	uid       atomic.Uint64
	userID    atomic.Value // string
	conn      atomic.Value // net.Conn
	data      sync.Map
	state     *StateMachine
	worker    atomic.Value // *usernet.WriteWorker

	lifecycle atomic.Value // *SessionLifecycle
}

// New creates a new DefaultSession bound to conn.
func New(conn net.Conn) *DefaultSession {
	s := &DefaultSession{
		state: NewStateMachine(),
	}
	if conn != nil {
		s.conn.Store(conn)
	}
	return s
}

// SetLifecycle binds the session to a lifecycle manager.
func (s *DefaultSession) SetLifecycle(lc *SessionLifecycle) {
	s.lifecycle.Store(lc)
}

func (s *DefaultSession) lifecyclePtr() *SessionLifecycle {
	v := s.lifecycle.Load()
	if v == nil {
		return nil
	}
	return v.(*SessionLifecycle)
}

// SetUID sets the agent UID.
func (s *DefaultSession) SetUID(uid uint64) { s.uid.Store(uid) }

// SetUserID sets the agent userID.
func (s *DefaultSession) SetUserID(userID string) { s.userID.Store(userID) }

// SetConn atomically swaps the underlying connection.
func (s *DefaultSession) SetConn(conn net.Conn) { s.conn.Store(conn) }

// BindWorker binds a write worker for outbound messages.
func (s *DefaultSession) BindWorker(w *usernet.WriteWorker) { s.worker.Store(w) }

// State returns the session state machine.
func (s *DefaultSession) State() *StateMachine { return s.state }

// UID returns the agent UID.
func (s *DefaultSession) UID() uint64 { return s.uid.Load() }

// UserID returns the agent userID.
func (s *DefaultSession) UserID() string {
	v, _ := s.userID.Load().(string)
	return v
}

// Conn returns the current connection.
func (s *DefaultSession) Conn() net.Conn {
	v := s.conn.Load()
	if v == nil {
		return nil
	}
	return v.(net.Conn)
}

// Send marshals and sends a protocol message to the client.
func (s *DefaultSession) Send(ctx context.Context, base *protocol.Base) error {
	w := s.worker.Load()
	if w == nil {
		return errors.New("no write worker bound")
	}
	worker, ok := w.(*usernet.WriteWorker)
	if !ok || worker == nil {
		return errors.New("no write worker bound")
	}
	return worker.Send(ctx, s.Conn(), base)
}

// CallDB performs a synchronous DB query through the configured DBClient.
func (s *DefaultSession) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	if db.Client() == nil {
		return nil, errors.New("db client not configured")
	}
	return db.Client().Query(ctx, db.Service(), queryType, args, opts...)
}

// GetData returns session-scoped data.
func (s *DefaultSession) GetData(key string) interface{} {
	v, _ := s.data.Load(key)
	return v
}

// SetData stores session-scoped data.
func (s *DefaultSession) SetData(key string, val interface{}) { s.data.Store(key, val) }

// Close stops the session lifecycle.
func (s *DefaultSession) Close() error {
	lc := s.lifecyclePtr()
	if lc == nil {
		return errors.New("session has no lifecycle")
	}
	return lc.Stop(s)
}

// Reset clears identity and data so the session can be reused from a pool.
// It must only be called while the session has no active lifecycle.
func (s *DefaultSession) Reset(conn net.Conn, uid uint64, userID string) {
	s.uid.Store(uid)
	s.userID.Store(userID)
	s.conn.Store(conn)
	s.worker.Store((*usernet.WriteWorker)(nil))
	s.data.Range(func(key, _ interface{}) bool {
		s.data.Delete(key)
		return true
	})
	s.state.Force(StatusInit)
}

// Lifecycle returns the bound lifecycle manager.
func (s *DefaultSession) Lifecycle() *SessionLifecycle {
	return s.lifecyclePtr()
}

// HandleRelogin hands a new connection to the lifecycle manager.
func (s *DefaultSession) HandleRelogin(conn net.Conn) error {
	lc := s.lifecyclePtr()
	if lc == nil {
		return errors.New("session has no lifecycle")
	}
	return lc.Relogin(s, conn)
}
