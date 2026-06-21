package user

import (
	"context"
	"net"

	"github.com/jekymicro/jekymicro/protocol"
	"github.com/jekymicro/jekymicro/user/internal/db"
	"github.com/jekymicro/jekymicro/user/interfaces"
	"github.com/jekymicro/jekymicro/user/manager"
	usernet "github.com/jekymicro/jekymicro/user/net"
	"github.com/jekymicro/jekymicro/user/registry"
	"github.com/jekymicro/jekymicro/user/session"
	"go.uber.org/zap"
)

// Module is an extension that registers protocol handlers and lifecycle hooks
// onto a Service.
type Module interface {
	Name() string
	Register(svc *Service)
}

// Agent is an alias kept for backward compatibility.
type Agent = interfaces.Session

// Service is the top-level user-tier orchestrator.
type Service struct {
	ctx        context.Context
	cancel     context.CancelFunc
	logger     *zap.Logger
	registry   *registry.Registry
	lifecycle  *registry.LifecycleRegistry
	manager    *manager.Manager
	writerPool *usernet.WriteWorkerList
	loginTracker  interfaces.LoginTracker
	authSender    interfaces.AuthSender
	agentLoader   interfaces.AgentLoader
	cyclic        interfaces.CyclicTrigger
	clientChSize  int
	serviceChSize int
}

// Option configures a Service.
type Option func(*Service)

func WithLogger(l *zap.Logger) Option { return func(s *Service) { s.logger = l } }
func WithDBClient(c interfaces.DBClient, name string) Option {
	return func(s *Service) { db.Set(c, name) }
}
func WithLoginTracker(t interfaces.LoginTracker) Option { return func(s *Service) { s.loginTracker = t } }
func WithAuthSender(fn interfaces.AuthSender) Option     { return func(s *Service) { s.authSender = fn } }
func WithAgentLoader(fn interfaces.AgentLoader) Option { return func(s *Service) { s.agentLoader = fn } }
func WithCyclicTrigger(fn interfaces.CyclicTrigger) Option {
	return func(s *Service) { s.cyclic = fn }
}
func WithClientChSize(size int) Option  { return func(s *Service) { s.clientChSize = size } }
func WithServiceChSize(size int) Option { return func(s *Service) { s.serviceChSize = size } }
func WithRegistry(r *registry.Registry) Option           { return func(s *Service) { s.registry = r } }
func WithLifecycle(l *registry.LifecycleRegistry) Option { return func(s *Service) { s.lifecycle = l } }
func WithManager(m *manager.Manager) Option              { return func(s *Service) { s.manager = m } }
func WithWriterPool(w *usernet.WriteWorkerList) Option   { return func(s *Service) { s.writerPool = w } }

// SetDBClient configures the global DB client and service name used by
// Session.CallDB. It is a convenience wrapper for applications that do not
// want to import the internal db package directly.
func SetDBClient(c interfaces.DBClient, name string) {
	db.Set(c, name)
}

// New creates a Service with the supplied options.
func New(opts ...Option) *Service {
	ctx, cancel := context.WithCancel(context.Background())
	s := &Service{
		ctx:       ctx,
		cancel:    cancel,
		logger:    zap.NewNop(),
		registry:  registry.New(),
		lifecycle: registry.NewLifecycle(),
	}
	for _, opt := range opts {
		opt(s)
	}
	if s.cyclic != nil {
		s.registry.RegisterCyclic(0, func(ctx context.Context, agent interfaces.Session) error {
			s.cyclic(ctx, agent)
			return nil
		})
	}
	if s.writerPool == nil {
		s.writerPool = usernet.InitAllWriteWorker()
	}
	if s.manager == nil {
		s.manager = manager.New(manager.Config{
			ShardCount:    manager.DefaultConfig().ShardCount,
			SleepPoolMax:  manager.DefaultConfig().SleepPoolMax,
			SleepPoolTTL:  manager.DefaultConfig().SleepPoolTTL,
			MsgChSize:     manager.DefaultConfig().MsgChSize,
			Hasher:        manager.DefaultConfig().Hasher,
			WriterPool:    s.writerPool,
			Logger:        s.logger,
			ClientChSize:  s.clientChSize,
			ServiceChSize: s.serviceChSize,
			Registry:      s.registry,
		})
	}
	return s
}

// Registry returns the handler registry.
func (s *Service) Registry() *registry.Registry { return s.registry }

// Lifecycle returns the lifecycle registry.
func (s *Service) Lifecycle() *registry.LifecycleRegistry { return s.lifecycle }

// Manager returns the agent manager.
func (s *Service) Manager() *manager.Manager { return s.manager }

// RegisterModule registers a module. The module immediately registers its
// handlers and hooks on the supplied Service.
func (s *Service) RegisterModule(m Module) {
	m.Register(s)
}

// OnConnect is called by the transport layer when a raw connection is accepted.
// It delegates session creation and lifecycle startup to the Manager.
func (s *Service) OnConnect(conn net.Conn) error {
	_, err := s.manager.OnConnect(s.ctx, conn)
	return err
}

// TakeoverConn implements transport.TakeoverHandler. It blocks until the
// session lifecycle ends, keeping the transport goroutine alive while the
// Service owns the connection read loop.
func (s *Service) TakeoverConn(conn net.Conn) bool {
	sess, err := s.manager.LookupByConn(s.ctx, conn)
	if err != nil || sess == nil {
		s.logger.Warn("takeover: connection not found", zap.Any("conn", conn))
		return false
	}
	ds, ok := sess.(*session.DefaultSession)
	if !ok {
		s.logger.Warn("takeover: unexpected session type", zap.Any("conn", conn))
		return false
	}
	if lc := ds.Lifecycle(); lc != nil {
		lc.Wait()
	}
	return true
}

// OnDisconnect is called by the transport layer when a connection closes.
func (s *Service) OnDisconnect(conn net.Conn) error {
	sess, err := s.manager.UnregisterConn(s.ctx, conn)
	if err != nil || sess == nil {
		return nil
	}
	// If this disconnect is for an old conn after relogin, do not kill the session.
	if sess.Conn() != conn {
		return nil
	}
	_ = sess.Close()
	if userID := sess.UserID(); userID != "" {
		// Only unregister from the userID shard if this session is still the one
		// registered there. A newer login may have kicked it out already.
		if current, _ := s.manager.GetAgent(s.ctx, userID); current == sess {
			_ = s.manager.UnregisterAgent(context.Background(), userID)
		}
	}
	return nil
}

// OnPacket dispatches a raw packet to the session's handler registry.
// It is not used when the Service takes over the connection read loop, but is
// kept to satisfy transport.PacketHandler.
func (s *Service) OnPacket(conn net.Conn, data []byte) error {
	sess, err := s.manager.LookupByConn(s.ctx, conn)
	if err != nil || sess == nil {
		s.logger.Warn("packet: connection not found", zap.Any("conn", conn))
		return nil
	}
	base, err := protocol.Unmarshal(data)
	if err != nil {
		s.logger.Error("packet: unmarshal failed", zap.Error(err))
		return err
	}
	if err := s.registry.Dispatch(sess, base); err != nil {
		s.logger.Error("packet: dispatch failed", zap.Uint32("msgId", base.MsgId), zap.Error(err))
		return err
	}
	return nil
}

// RegisterAgent promotes a connection to a fully registered real agent.
func (s *Service) RegisterAgent(conn net.Conn, userID string, uid uint64) error {
	sess, err := s.manager.RegisterAgent(s.ctx, conn, userID, uid)
	if err != nil {
		return err
	}

	if s.agentLoader != nil {
		if _, err := s.agentLoader(s.ctx, sess, interfaces.InitArgs{UID: uid, UserID: userID, Conn: conn, Agent: sess}); err != nil {
			return err
		}
	}

	if err := s.lifecycle.InvokeBeforeStartRealAgent(sess); err != nil {
		_ = sess.Close()
		return err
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
