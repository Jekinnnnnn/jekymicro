package manager

import (
	"errors"
	"net"
	"sync"
	"time"

	"github.com/jekymicro/jekymicro/user/interfaces"
)

// reloginer is implemented by sessions that support connection takeover.
type reloginer interface {
	HandleRelogin(conn net.Conn) error
}

// pooledSession holds a sleeping session with its sleep timestamp.
type pooledSession struct {
	agent     interfaces.Session
	sleepTime time.Time
}

// SleepPool is a bounded, TTL-evicting pool of unregistered sessions.
type SleepPool struct {
	mu      sync.Mutex
	items   []pooledSession
	maxSize int
	maxAge  time.Duration
}

// NewSleepPool creates a sleep pool with the given capacity and TTL.
func NewSleepPool(maxSize int, maxAge time.Duration) *SleepPool {
	return &SleepPool{
		maxSize: maxSize,
		maxAge:  maxAge,
		items:   make([]pooledSession, 0, maxSize),
	}
}

// Put adds a session to the pool. If the pool is full or the session is too old,
// it is closed and discarded.
func (p *SleepPool) Put(agent interfaces.Session) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.evictLocked()
	if len(p.items) >= p.maxSize {
		_ = agent.Close()
		return
	}
	p.items = append(p.items, pooledSession{agent: agent, sleepTime: time.Now()})
}

// Get removes and returns the most recently added session, or nil if empty.
func (p *SleepPool) Get() interfaces.Session {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.evictLocked()
	if len(p.items) == 0 {
		return nil
	}
	last := len(p.items) - 1
	item := p.items[last]
	p.items = p.items[:last]
	return item.agent
}

// Drain closes and removes all pooled sessions.
func (p *SleepPool) Drain() {
	p.mu.Lock()
	defer p.mu.Unlock()
	for _, item := range p.items {
		_ = item.agent.Close()
	}
	p.items = p.items[:0]
}

func (p *SleepPool) evictLocked() {
	now := time.Now()
	write := 0
	for _, item := range p.items {
		if now.Sub(item.sleepTime) <= p.maxAge {
			p.items[write] = item
			write++
		} else {
			_ = item.agent.Close()
		}
	}
	p.items = p.items[:write]
}

// shard owns a subset of online users, serialized through msgCh.
type shard struct {
	cfg       Config
	agents    map[string]interfaces.Session
	sleepPool *SleepPool
	msgCh     chan shardMsg
	done      chan struct{}
}

func newShard(cfg Config) *shard {
	return &shard{
		cfg:       cfg,
		agents:    make(map[string]interfaces.Session),
		sleepPool: NewSleepPool(cfg.SleepPoolMax, cfg.SleepPoolTTL),
		msgCh:     make(chan shardMsg, 32),
		done:      make(chan struct{}),
	}
}

func (s *shard) run(wg *sync.WaitGroup) {
	defer wg.Done()
	for msg := range s.msgCh {
		s.handle(msg)
	}
	close(s.done)
}

func (s *shard) handle(msg shardMsg) {
	switch m := msg.(type) {
	case msgRegister:
		s.handleRegister(m)
	case msgUnregister:
		s.handleUnregister(m)
	case msgKickout:
		s.handleKickout(m)
	case msgRelogin:
		s.handleRelogin(m)
	case msgStop:
		s.handleStop(m)
	case msgFetchOnline:
		s.handleFetchOnline(m)
	case msgGetAgent:
		s.handleGetAgent(m)
	}
}

func (s *shard) handleRegister(m msgRegister) {
	if old, ok := s.agents[m.args.UserID]; ok {
		s.kickoutLocked(old)
	}
	agent := m.args.Agent
	if agent == nil {
		m.resp <- registerResult{err: errNoAgent}
		return
	}
	s.agents[m.args.UserID] = agent
	m.resp <- registerResult{agent: agent}
}

func (s *shard) handleUnregister(m msgUnregister) {
	if agent, ok := s.agents[m.userID]; ok {
		delete(s.agents, m.userID)
		s.sleepPool.Put(agent)
	}
}

func (s *shard) handleKickout(m msgKickout) {
	if agent, ok := s.agents[m.userID]; ok {
		s.kickoutLocked(agent)
	}
}

func (s *shard) handleRelogin(m msgRelogin) {
	agent, ok := s.agents[m.userID]
	if !ok {
		m.resp <- errAgentNotFound
		return
	}
	if rh, ok := agent.(reloginer); ok {
		m.resp <- rh.HandleRelogin(m.conn)
		return
	}
	m.resp <- errReloginUnsupported
}

func (s *shard) handleStop(m msgStop) {
	if agent, ok := s.agents[m.userID]; ok {
		delete(s.agents, m.userID)
		_ = agent.Close()
	}
	if m.resp != nil {
		m.resp <- nil
	}
}

func (s *shard) handleFetchOnline(m msgFetchOnline) {
	ids := make([]string, 0, len(s.agents))
	for id := range s.agents {
		ids = append(ids, id)
	}
	m.resp <- ids
}

func (s *shard) handleGetAgent(m msgGetAgent) {
	m.resp <- s.agents[m.userID]
}

func (s *shard) kickoutLocked(agent interfaces.Session) {
	_ = agent.Close()
}

var errNoAgent = errors.New("register: no agent provided")
var errAgentNotFound = errors.New("agent not found")
var errReloginUnsupported = errors.New("relogin not supported by agent")
