package user

import (
	"context"
	"errors"
	"net"
	"sync"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/manager"
	usernet "github.com/jekymicro/jekymicro/user/net"
	"github.com/jekymicro/jekymicro/user/registry"
	"github.com/jekymicro/jekymicro/user/session"
	"go.uber.org/zap"
)

// Module is an extension that attaches/detaches per-session data.
type Module interface {
	Name() string
	OnAttach(agent interfaces.Session) error
	OnDetach(agent interfaces.Session) error
}

// Agent is an alias kept for backward compatibility.
type Agent = interfaces.Session

// Service is the top-level user-tier orchestrator.
type Service struct {
	mu            sync.RWMutex
	ctx           context.Context
	cancel        context.CancelFunc
	logger        *zap.Logger
	registry      *registry.Registry
	lifecycle     *registry.LifecycleRegistry
	manager       *manager.Manager
	writerPool    *usernet.WriteWorkerList
	dbClient      interfaces.DBClient
	dbService     string
	loginTracker  interfaces.LoginTracker
	authSender    interfaces.AuthSender
	kickoutSender interfaces.KickoutSender
	agentLoader   interfaces.AgentLoader
	agentSaver    interfaces.AgentSaver
	cyclic        interfaces.CyclicTrigger
	modules       []Module
	conns         map[net.Conn]*session.DefaultSession
}

// Option configures a Service.
type Option func(*Service)

func WithLogger(l *zap.Logger) Option { return func(s *Service) { s.logger = l } }
func WithDBClient(c interfaces.DBClient, name string) Option {
	return func(s *Service) { s.dbClient = c; s.dbService = name }
}
func WithLoginTracker(t interfaces.LoginTracker) Option { return func(s *Service) { s.loginTracker = t } }
func WithAuthSender(fn interfaces.AuthSender) Option     { return func(s *Service) { s.authSender = fn } }
func WithKickoutSender(fn interfaces.KickoutSender) Option {
	return func(s *Service) { s.kickoutSender = fn }
}
func WithAgentLoader(fn interfaces.AgentLoader) Option { return func(s *Service) { s.agentLoader = fn } }
func WithAgentSaver(fn interfaces.AgentSaver) Option   { return func(s *Service) { s.agentSaver = fn } }
func WithCyclicTrigger(fn interfaces.CyclicTrigger) Option {
	return func(s *Service) { s.cyclic = fn }
}
func WithRegistry(r *registry.Registry) Option              { return func(s *Service) { s.registry = r } }
func WithLifecycle(l *registry.LifecycleRegistry) Option    { return func(s *Service) { s.lifecycle = l } }
func WithManager(m *manager.Manager) Option                 { return func(s *Service) { s.manager = m } }
func WithWriterPool(w *usernet.WriteWorkerList) Option      { return func(s *Service) { s.writerPool = w } }

// New creates a Service with the supplied options.
func New(opts ...Option) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{
		ctx:       ctx,
		cancel:    cancel,
		logger:    zap.NewNop(),
		registry:  registry.New(),
		lifecycle: registry.NewLifecycle(),
		conns:     make(map[net.Conn]*session.DefaultSession),
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.manager == nil {
		s.manager = manager.New(manager.DefaultConfig())
	}
	if s.writerPool == nil {
		s.writerPool = usernet.InitAllWriteWorker()
	}
	return s
}

// Registry returns the handler registry.
func (s *Service) Registry() *registry.Registry { return s.registry }

// Lifecycle returns the lifecycle registry.
func (s *Service) Lifecycle() *registry.LifecycleRegistry { return s.lifecycle }

// Manager returns the agent manager.
func (s *Service) Manager() *manager.Manager { return s.manager }

// RegisterModule registers a module. Modules are attached to new sessions.
func (s *Service) RegisterModule(m Module) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.modules = append(s.modules, m)
}

// OnConnect is called by the transport layer when a raw connection is accepted.
func (s *Service) OnConnect(conn net.Conn) {
	sess := session.New(conn, s.dbClient, s.dbService)
	sess.BindWorker(s.writerPool.GetWorker(""))
	sess.SetLifecycle(s.newSessionLifecycle())

	s.mu.Lock()
	s.conns[conn] = sess
	s.mu.Unlock()

	for _, m := range s.modules {
		if err := m.OnAttach(sess); err != nil {
			s.logger.Error("module attach failed", zap.String("module", m.Name()), zap.Error(err))
		}
	}
}

// TakeoverConn starts the lifecycle for a connection previously passed to OnConnect.
func (s *Service) TakeoverConn(conn net.Conn) {
	s.mu.RLock()
	sess, ok := s.conns[conn]
	s.mu.RUnlock()
	if !ok {
		s.logger.Warn("takeover: connection not found", zap.Any("conn", conn))
		return
	}
	lc := s.newSessionLifecycle()
	sess.SetLifecycle(lc)
	if err := lc.Start(s.ctx, sess); err != nil {
		s.logger.Error("start session failed", zap.Error(err))
	}
}

// OnDisconnect is called by the transport layer when a connection closes.
func (s *Service) OnDisconnect(conn net.Conn) {
	s.mu.Lock()
	sess, ok := s.conns[conn]
	delete(s.conns, conn)
	s.mu.Unlock()
	if ok {
		_ = sess.Close()
		for _, m := range s.modules {
			if err := m.OnDetach(sess); err != nil {
				s.logger.Error("module detach failed", zap.String("module", m.Name()), zap.Error(err))
			}
		}
	}
}

// OnPacket dispatches a raw packet to the session's handler registry.
func (s *Service) OnPacket(conn net.Conn, data []byte) {
	s.mu.RLock()
	sess, ok := s.conns[conn]
	s.mu.RUnlock()
	if !ok {
		s.logger.Warn("packet: connection not found", zap.Any("conn", conn))
		return
	}
	base, err := protocol.Unmarshal(data)
	if err != nil {
		s.logger.Error("packet: unmarshal failed", zap.Error(err))
		return
	}
	if err := s.registry.Dispatch(sess, base); err != nil {
		s.logger.Error("packet: dispatch failed", zap.Uint32("msgId", base.MsgId), zap.Error(err))
	}
}

// RegisterAgent promotes a connection to a fully registered real agent.
func (s *Service) RegisterAgent(conn net.Conn, userID string, uid uint64) error {
	s.mu.Lock()
	sess, ok := s.conns[conn]
	s.mu.Unlock()
	if !ok {
		return errors.New("session not found for conn")
	}
	sess.SetUID(uid)
	sess.SetUserID(userID)
	sess.BindWorker(s.writerPool.GetWorker(userID))

	if s.agentLoader != nil {
		if _, err := s.agentLoader(s.ctx, sess, interfaces.InitArgs{UID: uid, UserID: userID, Conn: conn, Agent: sess}); err != nil {
			return err
		}
	}

	registered, err := s.manager.RegisterAgent(s.ctx, interfaces.InitArgs{UID: uid, UserID: userID, Conn: conn, Agent: sess})
	if err != nil {
		return err
	}
	// registered is the same session in our simplified design.
	_ = registered

	if err := s.lifecycle.InvokeBeforeStartRealAgent(sess); err != nil {
		_ = sess.Close()
		return err
	}
	if _, ok := sess.State().Transition(session.StatusInit, session.StatusListening); !ok {
		_ = sess.Close()
		return errors.New("session transitioned unexpectedly")
	}
	if s.loginTracker != nil {
		s.loginTracker.FinishLogin(sess)
	}
	if s.authSender != nil {
		return s.authSender(s.ctx, sess, false, 0)
	}
	return nil
}

// Stop shuts down the service and all active sessions.
func (s *Service) Stop() error {
	s.cancel()
	_ = s.manager.StopAll(s.ctx)
	s.writerPool.StopAll()
	return nil
}

func (s *Service) newSessionLifecycle() *session.SessionLifecycle {
	return &session.SessionLifecycle{
		Logger: s.logger,
		Cyclic: func(ctx context.Context, sess *session.DefaultSession) {
			if s.cyclic != nil {
				s.cyclic(ctx, sess)
			}
		},
	}
}
