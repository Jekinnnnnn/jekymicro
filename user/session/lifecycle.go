package session

import (
	"context"
	"errors"
	"net"
	"runtime/debug"
	"time"

	"github.com/jekymicro/jekymicro/protocol"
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
	Logger *zap.Logger
	// Cyclic is called on each ticker tick.
	Cyclic func(ctx context.Context, s *DefaultSession)
}

// Start begins the session lifecycle. It expects the session to be in StatusInit.
// Callers usually invoke it in a goroutine. The session transitions to
// StatusListening later via Service.RegisterAgent.
func (lc *SessionLifecycle) Start(parentCtx context.Context, s *DefaultSession) error {
	if s.state.Status() != StatusInit {
		return errors.New("session not in init state")
	}
	s.ctx, s.cancel = context.WithCancel(parentCtx)
	s.clientCh = make(chan clientMsg, 32)
	s.serviceCh = make(chan serviceMsg, 8)
	s.newConnCh = make(chan net.Conn, 1)
	s.ticker = time.NewTicker(time.Second)
	s.wg.Add(1)
	go lc.mainLoop(s)
	s.wg.Add(1)
	go lc.readClientMessage(s)
	return nil
}

// Stop shuts down the session lifecycle and waits for goroutines to exit.
func (lc *SessionLifecycle) Stop(s *DefaultSession, outsideUnregister bool) error {
	if outsideUnregister {
		// ignore
	}
	status := s.state.Status()
	if status == StatusClosing || status == StatusSleep {
		return nil
	}
	if status == StatusChangingConn {
		if _, ok := s.state.Transition(StatusChangingConn, StatusClosing); !ok {
			return nil
		}
	} else if _, ok := s.state.Transition(StatusListening, StatusClosing); !ok {
		if _, ok := s.state.Transition(StatusInit, StatusClosing); !ok {
			return errors.New("session could not transition to closing")
		}
	}
	if s.cancel != nil {
		s.cancel()
	}
	if s.ticker != nil {
		s.ticker.Stop()
	}
	s.wg.Wait()
	return nil
}

// Relogin hands a new connection to the session mainLoop.
func (lc *SessionLifecycle) Relogin(s *DefaultSession, conn net.Conn) error {
	select {
	case s.newConnCh <- conn:
		return nil
	case <-s.ctx.Done():
		return s.ctx.Err()
	}
}

func (lc *SessionLifecycle) mainLoop(s *DefaultSession) {
	defer s.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			lc.log("mainLoop panic", r)
			_ = lc.Stop(s, false)
		}
	}()
	for {
		select {
		case <-s.ctx.Done():
			return
		case cm := <-s.clientCh:
			_ = s.Send(s.ctx, cm.base)
		case sm := <-s.serviceCh:
			_ = s.Send(s.ctx, sm.base)
		case conn := <-s.newConnCh:
			lc.changeConn(s, conn)
		case <-s.ticker.C:
			if lc.Cyclic != nil {
				lc.Cyclic(s.ctx, s)
			}
		}
	}
}

func (lc *SessionLifecycle) changeConn(s *DefaultSession, conn net.Conn) {
	if _, ok := s.state.Transition(StatusListening, StatusChangingConn); !ok {
		return
	}
	oldConn := s.Conn()
	s.SetConn(conn)
	if oldConn != nil {
		go func() { _ = oldConn.Close() }()
	}
	s.wg.Add(1)
	go lc.readClientMessage(s)
	s.state.Transition(StatusChangingConn, StatusListening)
}

func (lc *SessionLifecycle) readClientMessage(s *DefaultSession) {
	defer s.wg.Done()
	defer func() {
		if r := recover(); r != nil {
			lc.log("readClientMessage panic", r)
			_ = lc.Stop(s, false)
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
		case <-s.ctx.Done():
			return
		default:
		}
		n, err := conn.Read(buf)
		if err != nil {
			// Connection closed or error: stop the session unless we are already changing.
			if s.state.Status() != StatusChangingConn {
				_ = lc.Stop(s, false)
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
			_ = lc.Stop(s, false)
			return
		}
		leftover = rem
		for _, p := range packets {
			select {
			case s.clientCh <- clientMsg{base: p}:
			case <-s.ctx.Done():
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
