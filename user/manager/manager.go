package manager

import (
	"context"
	"net"
	"runtime"
	"sync"
	"time"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

// Config configures the agent manager.
type Config struct {
	ShardCount   int
	SleepPoolMax int
	SleepPoolTTL time.Duration
	Hasher       Hasher
}

// DefaultConfig returns a Config with sensible defaults.
func DefaultConfig() Config {
	return Config{
		ShardCount:   runtime.NumCPU(),
		SleepPoolMax: 1024,
		SleepPoolTTL: 5 * time.Minute,
		Hasher:       NewDefaultHasher(),
	}
}

// Manager shards online agents by userID. Each shard is serialized by a goroutine.
type Manager struct {
	cfg    Config
	shards []*shard
	wg     sync.WaitGroup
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
	return m
}

func (m *Manager) shardFor(userID string) *shard {
	h := m.cfg.Hasher.Sum64(userID)
	return m.shards[h%uint64(len(m.shards))]
}

// RegisterAgent registers an agent for userID. If an agent is already registered,
// it is kicked out first.
func (m *Manager) RegisterAgent(ctx context.Context, args interfaces.InitArgs) (interfaces.Session, error) {
	resp := make(chan registerResult, 1)
	s := m.shardFor(args.UserID)
	select {
	case s.msgCh <- msgRegister{args: args, resp: resp}:
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	select {
	case res := <-resp:
		return res.agent, res.err
	case <-ctx.Done():
		return nil, ctx.Err()
	}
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
		select {
		case <-s.done:
		default:
			close(s.msgCh)
		}
	}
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
