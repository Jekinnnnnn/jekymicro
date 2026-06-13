package session

import (
	"context"
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"

	"github.com/asim/go-micro/v3/client"
	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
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
	dbClient  interfaces.DBClient
	dbService string
	lifecycle *SessionLifecycle

	// Lifecycle internals, managed by SessionLifecycle.
	ctx       context.Context
	cancel    context.CancelFunc
	clientCh  chan clientMsg
	serviceCh chan serviceMsg
	newConnCh chan net.Conn
	ticker    *time.Ticker
	wg        sync.WaitGroup
}

// New creates a new DefaultSession bound to conn.
func New(conn net.Conn, db interfaces.DBClient, dbService string) *DefaultSession {
	s := &DefaultSession{
		state:     NewStateMachine(),
		dbClient:  db,
		dbService: dbService,
	}
	if conn != nil {
		s.conn.Store(conn)
	}
	return s
}

// SetLifecycle binds the session to a lifecycle manager.
func (s *DefaultSession) SetLifecycle(lc *SessionLifecycle) { s.lifecycle = lc }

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
		conn := s.Conn()
		if conn == nil {
			return errors.New("no connection")
		}
		data, err := protocol.Marshal(base)
		if err != nil {
			return err
		}
		_, err = conn.Write(data)
		return err
	}
	return w.(*usernet.WriteWorker).Send(ctx, s.Conn(), base)
}

// CallDB performs a synchronous DB query through the injected DBClient.
func (s *DefaultSession) CallDB(ctx context.Context, queryType uint32, args []byte, opts ...client.CallOption) ([]byte, error) {
	if s.dbClient == nil {
		return nil, errors.New("db client not configured")
	}
	return s.dbClient.Query(ctx, s.dbService, queryType, args, opts...)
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
	if s.lifecycle == nil {
		return errors.New("session has no lifecycle")
	}
	return s.lifecycle.Stop(s, false)
}

// HandleRelogin hands a new connection to the lifecycle manager.
func (s *DefaultSession) HandleRelogin(conn net.Conn) error {
	if s.lifecycle == nil {
		return errors.New("session has no lifecycle")
	}
	return s.lifecycle.Relogin(s, conn)
}
