package manager

import (
	"errors"
	"net"
	"sync"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

// connMsg is the sum-type message processed by the connShard goroutine.
type connMsg interface {
	connTag()
}

type msgConnRegister struct {
	conn  net.Conn
	agent interfaces.Session
	resp  chan<- error
}

func (msgConnRegister) connTag() {}

type msgConnUnregister struct {
	conn net.Conn
	resp chan<- interfaces.Session
}

func (msgConnUnregister) connTag() {}

type msgConnLookup struct {
	conn net.Conn
	resp chan<- interfaces.Session
}

func (msgConnLookup) connTag() {}

type msgConnSwap struct {
	oldConn net.Conn
	newConn net.Conn
	agent   interfaces.Session
	resp    chan<- error
}

func (msgConnSwap) connTag() {}

// connShard owns the conn -> agent index. All access is serialized through
// its message channel to keep the actor model consistent with userID shards.
type connShard struct {
	mu       sync.Mutex
	conns    map[net.Conn]interfaces.Session
	msgCh    chan connMsg
	closing  bool
	inflight sync.WaitGroup
	done     chan struct{}
	closeOnce sync.Once
}

func newConnShard(msgChSize int) *connShard {
	if msgChSize <= 0 {
		msgChSize = 256
	}
	return &connShard{
		conns: make(map[net.Conn]interfaces.Session),
		msgCh: make(chan connMsg, msgChSize),
		done:  make(chan struct{}),
	}
}

func (cs *connShard) run(wg *sync.WaitGroup) {
	defer wg.Done()
	defer func() {
		for _, agent := range cs.conns {
			_ = agent.Close()
		}
		close(cs.done)
	}()
	for msg := range cs.msgCh {
		cs.handle(msg)
	}
}

func (cs *connShard) send(msg connMsg) error {
	cs.mu.Lock()
	if cs.closing {
		cs.mu.Unlock()
		return errors.New("conn shard closed")
	}
	cs.inflight.Add(1)
	cs.mu.Unlock()
	defer cs.inflight.Done()
	cs.msgCh <- msg
	return nil
}

func (cs *connShard) closeMsgCh() {
	cs.closeOnce.Do(func() {
		cs.mu.Lock()
		cs.closing = true
		cs.mu.Unlock()
		cs.inflight.Wait()
		close(cs.msgCh)
	})
}

func (cs *connShard) handle(msg connMsg) {
	switch m := msg.(type) {
	case msgConnRegister:
		cs.conns[m.conn] = m.agent
		if m.resp != nil {
			m.resp <- nil
		}
	case msgConnUnregister:
		agent := cs.conns[m.conn]
		if agent != nil {
			delete(cs.conns, m.conn)
		}
		if m.resp != nil {
			m.resp <- agent
		}
	case msgConnLookup:
		if m.resp != nil {
			m.resp <- cs.conns[m.conn]
		}
	case msgConnSwap:
		if m.oldConn != nil {
			delete(cs.conns, m.oldConn)
		}
		if m.newConn != nil && m.agent != nil {
			cs.conns[m.newConn] = m.agent
		}
		if m.resp != nil {
			m.resp <- nil
		}
	}
}
