package session

import (
	"context"
	"errors"
	"net"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/registry"
	"go.uber.org/zap"
)

// clientMsg carries a parsed client packet.
type clientMsg struct {
	base *protocol.Base
}

// serviceMsg carries a server-side packet.
type serviceMsg struct {
	base *protocol.Base
}

// SessionLifecycle manages the goroutines for a single session.
type SessionLifecycle struct {
	Logger        *zap.Logger
	Registry      *registry.Registry
	OnConnChange  func(s *DefaultSession, oldConn, newConn net.Conn)
	ClientChSize  int
	ServiceChSize int

	started  atomic.Bool
	stopOnce sync.Once
	stopCh   chan struct{}
	ctx      context.Context
	cancel   context.CancelFunc
	clientCh chan clientMsg
	serviceCh    chan serviceMsg
	newConnCh    chan net.Conn
	ticker       *time.Ticker
	readerStopCh chan struct{}
	done         chan struct{}
	wg           sync.WaitGroup
}

// Start begins the session lifecycle. It expects the session to be in StatusInit.
// Callers usually invoke it directly; Start launches goroutines and returns.
func (lc *SessionLifecycle) Start(parentCtx context.Context, s *DefaultSession) error {
	if !lc.started.CompareAndSwap(false, true) {
		return errors.New("lifecycle already started")
	}
	if s.state.Status() != StatusInit {
		lc.started.Store(false)
		return errors.New("session not in init state")
	}
	lc.ctx, lc.cancel = context.WithCancel(parentCtx)
	clientChSize := lc.ClientChSize
	if clientChSize <= 0 {
		clientChSize = 256
	}
	serviceChSize := lc.ServiceChSize
	if serviceChSize <= 0 {
		serviceChSize = 64
	}
	lc.clientCh = make(chan clientMsg, clientChSize)
	lc.serviceCh = make(chan serviceMsg, serviceChSize)
	lc.newConnCh = make(chan net.Conn, 1)
	lc.stopCh = make(chan struct{})
	lc.ticker = time.NewTicker(time.Second)
	lc.readerStopCh = make(chan struct{})
	lc.done = make(chan struct{})

	lc.wg.Add(1)
	go lc.mainLoop(s)
	lc.wg.Add(1)
	go lc.readClientMessage(s, lc.readerStopCh)
	return nil
}

// Stop shuts down the session lifecycle and waits for goroutines to exit.
func (lc *SessionLifecycle) Stop(s *DefaultSession) error {
	if !lc.started.CompareAndSwap(true, false) {
		return nil
	}
	status := s.state.Status()
	if status == StatusClosing || status == StatusSleep {
		<-lc.done
		return nil
	}

	transitioned := false
	if status == StatusChangingConn {
		_, transitioned = s.state.Transition(StatusChangingConn, StatusClosing)
	} else {
		_, transitioned = s.state.Transition(StatusListening, StatusClosing)
		if !transitioned {
			_, transitioned = s.state.Transition(StatusInit, StatusClosing)
		}
	}

	lc.stopOnce.Do(func() { close(lc.stopCh) })
	lc.cancel()
	lc.ticker.Stop()

	<-lc.done
	if !transitioned {
		return errors.New("session could not transition to closing")
	}
	return nil
}

// Wait blocks until the lifecycle has stopped.
func (lc *SessionLifecycle) Wait() {
	d := lc.done
	if d == nil {
		return
	}
	<-d
}

// Relogin hands a new connection to the session mainLoop.
func (lc *SessionLifecycle) Relogin(s *DefaultSession, conn net.Conn) error {
	if !lc.started.Load() {
		_ = conn.Close()
		return errors.New("lifecycle not started")
	}
	select {
	case lc.newConnCh <- conn:
		return nil
	case <-lc.stopCh:
		_ = conn.Close()
		return errors.New("lifecycle stopped")
	}
}

func (lc *SessionLifecycle) mainLoop(s *DefaultSession) {
	defer lc.wg.Done()
	defer close(lc.done)
	defer func() { close(lc.readerStopCh) }()
	defer func() {
		if r := recover(); r != nil {
			lc.log("mainLoop panic", r)
		}
	}()
	for {
		select {
		case <-lc.ctx.Done():
			return
		case <-lc.stopCh:
			return
		case cm := <-lc.clientCh:
			_ = s.Send(lc.ctx, cm.base)
		case sm := <-lc.serviceCh:
			_ = s.Send(lc.ctx, sm.base)
		case conn := <-lc.newConnCh:
			if !lc.changeConn(s, conn) {
				_ = conn.Close()
			}
		case <-lc.ticker.C:
			if lc.Registry != nil {
				if err := lc.Registry.InvokeCyclic(lc.ctx, s); err != nil {
					lc.log("cyclic handler error", err)
				}
			}
		}
	}
}

// changeConn swaps the connection and returns true on success.
func (lc *SessionLifecycle) changeConn(s *DefaultSession, conn net.Conn) bool {
	if _, ok := s.state.Transition(StatusListening, StatusChangingConn); !ok {
		return false
	}

	oldStopCh := lc.readerStopCh
	lc.readerStopCh = make(chan struct{})

	oldConn := s.Conn()
	s.SetConn(conn)
	if lc.OnConnChange != nil {
		lc.OnConnChange(s, oldConn, conn)
	}
	if oldConn != nil {
		go func() { _ = oldConn.Close() }()
	}

	lc.wg.Add(1)
	go lc.readClientMessage(s, lc.readerStopCh)

	// Unblock the old reader promptly.
	close(oldStopCh)

	s.state.Transition(StatusChangingConn, StatusListening)
	return true
}

func (lc *SessionLifecycle) readClientMessage(s *DefaultSession, stopCh chan struct{}) {
	defer lc.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			lc.log("readClientMessage panic", r)
			_ = lc.Stop(s)
		}
	}()
	conn := s.Conn()
	if conn == nil {
		return
	}
	buf := make([]byte, 4096)
	var leftover []byte
	for {
		select {
		case <-lc.ctx.Done():
			return
		case <-stopCh:
			return
		default:
		}
		n, err := conn.Read(buf)
		if err != nil {
			// Connection closed or error: stop the session unless we are already changing.
			if s.state.Status() != StatusChangingConn {
				_ = lc.Stop(s)
			}
			return
		}
		if n == 0 {
			time.Sleep(5 * time.Millisecond)
			continue
		}
		data := append(leftover, buf[:n]...)
		packets, rem, err := protocol.SplitPackets(data)
		if err != nil {
			lc.log("split packets failed", err)
			_ = lc.Stop(s)
			return
		}
		leftover = rem
		for _, p := range packets {
			select {
			case lc.clientCh <- clientMsg{base: p}:
			case <-lc.ctx.Done():
				return
			case <-stopCh:
				return
			}
		}
	}
}

func (lc *SessionLifecycle) log(msg string, err interface{}) {
	if lc.Logger != nil {
		lc.Logger.Error(msg, zap.Any("error", err), zap.String("stack", string(debug.Stack())))
	}
}
