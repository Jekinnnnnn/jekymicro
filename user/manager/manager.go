package manager

import (
	"context"
	"errors"
	"net"
	"runtime"
	"sync"
	"time"

	"github.com/jekymicro/jekymicro/user/interfaces"
	usernet "github.com/jekymicro/jekymicro/user/net"
	"github.com/jekymicro/jekymicro/user/registry"
	"github.com/jekymicro/jekymicro/user/session"
	"go.uber.org/zap"
)

// Config configures the agent manager.
type Config struct {
	ShardCount    int
	SleepPoolMax  int
	SleepPoolTTL  time.Duration
	MsgChSize     int
	Hasher        Hasher
	WriterPool    *usernet.WriteWorkerList
	Logger        *zap.Logger
	ClientChSize  int
	ServiceChSize int
	Registry      *registry.Registry
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		ShardCount:   runtime.NumCPU(),
		SleepPoolMax: 1024,
		SleepPoolTTL: 5 * time.Minute,
		MsgChSize:    256,
		Hasher:       NewDefaultHasher(),
	}
}

// Manager shards online agents by userID. Each shard is serialized by a goroutine.
// A separate connShard owns the net.Conn -> agent index.
type Manager struct {
	cfg       Config
	shards    []*shard
	connShard *connShard
	wg        sync.WaitGroup
}

// New creates and starts a Manager.
func New(cfg Config) *Manager {
	if cfg.ShardCount <= 0 {
		cfg.ShardCount = runtime.NumCPU()
	}
	if cfg.SleepPoolMax <= 0 {
		cfg.SleepPoolMax = 1024
	}
	if cfg.SleepPoolTTL <= 0 {
		cfg.SleepPoolTTL = 5 * time.Minute
	}
	if cfg.MsgChSize <= 0 {
		cfg.MsgChSize = 256
	}
	if cfg.Hasher == nil {
		cfg.Hasher = NewDefaultHasher()
	}
	m := &Manager{cfg: cfg}
	for i := 0; i < cfg.ShardCount; i++ {
		s := newShard(cfg)
		m.shards = append(m.shards, s)
		m.wg.Add(1)
		go s.run(&m.wg)
	}
	m.connShard = newConnShard(cfg.MsgChSize)
	m.wg.Add(1)
	go m.connShard.run(&m.wg)
	return m
}

// OnConnect creates a pre-session for a raw connection, starts its lifecycle,
// and registers the conn -> session mapping.
func (m *Manager) OnConnect(ctx context.Context, conn net.Conn) (interfaces.Session, error) {
	sess := session.New(conn)
	if m.cfg.WriterPool != nil {
		sess.BindWorker(m.cfg.WriterPool.GetWorker(""))
	}

	lc := m.newSessionLifecycle()
	sess.SetLifecycle(lc)
	if err := lc.Start(ctx, sess); err != nil {
		return nil, err
	}

	if err := m.RegisterConn(ctx, conn, sess); err != nil {
		_ = sess.Close()
		return nil, err
	}
	return sess, nil
}

// RegisterOnConnect combines OnConnect and RegisterAgent: it creates a session
// from conn and immediately promotes it to a real agent for userID/uid.
func (m *Manager) RegisterOnConnect(ctx context.Context, conn net.Conn, userID string, uid uint64) (interfaces.Session, error) {
	if _, err := m.OnConnect(ctx, conn); err != nil {
		return nil, err
	}
	return m.RegisterAgent(ctx, conn, userID, uid)
}

func (m *Manager) newSessionLifecycle() *session.SessionLifecycle {
	return &session.SessionLifecycle{
		Logger: m.cfg.Logger,
		Registry: m.cfg.Registry,
		OnConnChange: func(sess *session.DefaultSession, oldConn, newConn net.Conn) {
			if err := m.SwapConn(context.Background(), oldConn, newConn, sess); err != nil {
				if m.cfg.Logger != nil {
					m.cfg.Logger.Error("conn swap failed", zap.Error(err))
				}
			}
		},
		ClientChSize:  m.cfg.ClientChSize,
		ServiceChSize: m.cfg.ServiceChSize,
	}
}

func (m *Manager) shardFor(userID string) *shard {
	h := m.cfg.Hasher.Sum64(userID)
	return m.shards[h%uint64(len(m.shards))]
}

// RegisterAgent promotes the session bound to conn to a real agent for userID.
// If a sleeping session is available in the shard's sleep pool, it is reused.
func (m *Manager) RegisterAgent(ctx context.Context, conn net.Conn, userID string, uid uint64) (interfaces.Session, error) {
	preSess, err := m.LookupByConn(ctx, conn)
	if err != nil {
		return nil, err
	}

	resp := make(chan registerResult, 1)
	s := m.shardFor(userID)
	select {
	case s.msgCh <- msgRegister{args: interfaces.InitArgs{UID: uid, UserID: userID, Conn: conn, Agent: preSess}, resp: resp}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}

	var agent interfaces.Session
	select {
	case res := <-resp:
		agent = res.agent
		err = res.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	if err != nil {
		return nil, err
	}

	ds, ok := agent.(*session.DefaultSession)
	if !ok {
		return nil, errors.New("unexpected session type")
	}

	if agent != preSess {
		// Reused a sleeping session: start a fresh lifecycle and take over the conn mapping.
		lc := m.newSessionLifecycle()
		ds.SetLifecycle(lc)
		if err := lc.Start(ctx, ds); err != nil {
			return nil, err
		}
		if err := m.SwapConn(ctx, conn, conn, agent); err != nil {
			_ = ds.Close()
			return nil, err
		}
		_ = preSess.Close()
	}

	if m.cfg.WriterPool != nil {
		ds.BindWorker(m.cfg.WriterPool.GetWorker(userID))
	}

	if _, ok := ds.State().Transition(session.StatusInit, session.StatusListening); !ok {
		_ = ds.Close()
		return nil, errors.New("session transitioned unexpectedly")
	}

	return agent, nil
}

// UnregisterAgent removes the agent for userID and moves it to the sleep pool.
func (m *Manager) UnregisterAgent(ctx context.Context, userID string) error {
	return m.sendSimple(ctx, userID, msgUnregister{userID: userID})
}

// KickoutAgent closes the agent for userID.
func (m *Manager) KickoutAgent(ctx context.Context, userID string, code uint32) error {
	return m.sendSimple(ctx, userID, msgKickout{userID: userID, code: code})
}

// ReloginAgent hands a new connection to the existing agent for userID.
func (m *Manager) ReloginAgent(ctx context.Context, userID string, conn net.Conn) error {
	resp := make(chan error, 1)
	s := m.shardFor(userID)
	select {
	case s.msgCh <- msgRelogin{userID: userID, conn: conn, resp: resp}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case err := <-resp:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// StopAgent stops and removes the agent for userID.
func (m *Manager) StopAgent(ctx context.Context, userID string) error {
	resp := make(chan error, 1)
	s := m.shardFor(userID)
	select {
	case s.msgCh <- msgStop{userID: userID, resp: resp}:
	case <-ctx.Done():
		return ctx.Err()
	}
	select {
	case <-resp:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// GetAgent returns the active agent for userID, or nil.
func (m *Manager) GetAgent(ctx context.Context, userID string) (interfaces.Session, error) {
	resp := make(chan interfaces.Session, 1)
	s := m.shardFor(userID)
	select {
	case s.msgCh <- msgGetAgent{userID: userID, resp: resp}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case agent := <-resp:
		return agent, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// RegisterConn binds a raw connection to a session.
func (m *Manager) RegisterConn(ctx context.Context, conn net.Conn, agent interfaces.Session) error {
	resp := make(chan error, 1)
	if err := m.connShard.send(msgConnRegister{conn: conn, agent: agent, resp: resp}); err != nil {
		return err
	}
	select {
	case err := <-resp:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// UnregisterConn removes a connection from the index and returns the
// previously bound session, if any.
func (m *Manager) UnregisterConn(ctx context.Context, conn net.Conn) (interfaces.Session, error) {
	resp := make(chan interfaces.Session, 1)
	if err := m.connShard.send(msgConnUnregister{conn: conn, resp: resp}); err != nil {
		return nil, err
	}
	select {
	case agent := <-resp:
		return agent, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// LookupByConn returns the session bound to conn, or nil.
func (m *Manager) LookupByConn(ctx context.Context, conn net.Conn) (interfaces.Session, error) {
	resp := make(chan interfaces.Session, 1)
	if err := m.connShard.send(msgConnLookup{conn: conn, resp: resp}); err != nil {
		return nil, err
	}
	select {
	case agent := <-resp:
		return agent, nil
	case <-ctx.Done():
		return nil, ctx.Err()
	}
}

// SwapConn atomically replaces oldConn with newConn for the given session.
func (m *Manager) SwapConn(ctx context.Context, oldConn, newConn net.Conn, agent interfaces.Session) error {
	resp := make(chan error, 1)
	if err := m.connShard.send(msgConnSwap{oldConn: oldConn, newConn: newConn, agent: agent, resp: resp}); err != nil {
		return err
	}
	select {
	case err := <-resp:
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}

// FetchOnlineUsers returns all registered userIDs.
func (m *Manager) FetchOnlineUsers(ctx context.Context) ([]string, error) {
	resps := make([]chan []string, len(m.shards))
	for i, s := range m.shards {
		ch := make(chan []string, 1)
		resps[i] = ch
		select {
		case s.msgCh <- msgFetchOnline{resp: ch}:
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	out := make([]string, 0, 1024)
	for _, ch := range resps {
		select {
		case ids := <-ch:
			out = append(out, ids...)
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	return out, nil
}

// StopAll stops all shard goroutines and drains sleep pools.
func (m *Manager) StopAll(ctx context.Context) error {
	for _, s := range m.shards {
		s.closeMsgCh()
	}
	m.connShard.closeMsgCh()
	done := make(chan struct{})
	go func() {
		m.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		for _, s := range m.shards {
			s.sleepPool.Drain()
		}
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func (m *Manager) sendSimple(ctx context.Context, userID string, msg shardMsg) error {
	s := m.shardFor(userID)
	select {
	case s.msgCh <- msg:
	case <-ctx.Done():
		return ctx.Err()
	}
	return nil
}
