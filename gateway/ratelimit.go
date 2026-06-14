package gateway

import (
	"sync"
	"time"
)

const defaultSampleSize = 100
const sampleGroupSize = 10
const weightDecay = 0.07

// RateLimiter tracks per-backend RTT samples and a login wait queue.
type RateLimiter struct {
	lock     sync.RWMutex
	services map[string]*serviceRTTSample

	waitLock sync.RWMutex
	waitHead *WaitNode
	waitLen  uint32
}

// WaitNode represents a client waiting for an available backend.
type WaitNode struct {
	Pos  int
	next *WaitNode
}

// NewRateLimiter creates an empty rate limiter.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		services: make(map[string]*serviceRTTSample),
	}
}

// HasService reports whether an RTT sample series exists for addr.
func (r *RateLimiter) HasService(addr string) bool {
	r.lock.RLock()
	_, ok := r.services[addr]
	r.lock.RUnlock()
	return ok
}

// AllServices returns a snapshot of all addresses being tracked.
func (r *RateLimiter) AllServices() map[string]struct{} {
	r.lock.RLock()
	defer r.lock.RUnlock()
	out := make(map[string]struct{}, len(r.services))
	for addr := range r.services {
		out[addr] = struct{}{}
	}
	return out
}

// DelService removes the RTT tracking for addr.
func (r *RateLimiter) DelService(addr string) {
	r.lock.Lock()
	delete(r.services, addr)
	r.lock.Unlock()
}

// AddRTT records a round-trip sample for the given backend address.
func (r *RateLimiter) AddRTT(addr string, sample time.Duration) {
	r.lock.Lock()
	svc, ok := r.services[addr]
	if !ok {
		svc = newServiceRTTSample(defaultSampleSize)
		r.services[addr] = svc
	}
	r.lock.Unlock()
	svc.add(sample)
}

// AverageRTT returns the weighted average RTT for addr, or 0 if unknown.
func (r *RateLimiter) AverageRTT(addr string) time.Duration {
	r.lock.RLock()
	svc, ok := r.services[addr]
	r.lock.RUnlock()
	if !ok {
		return 0
	}
	return svc.average()
}

// ShouldDrop returns true if addr's weighted average RTT exceeds
// timeout*threshold. It is used as a soft overload discard rule.
func (r *RateLimiter) ShouldDrop(addr string, timeout time.Duration, threshold float64) bool {
	avg := r.AverageRTT(addr)
	if timeout <= 0 {
		return false
	}
	return float64(avg) >= float64(timeout)*threshold
}

type serviceRTTSample struct {
	lock sync.RWMutex
	rtt  []time.Duration
	head int
	tail int
}

func newServiceRTTSample(size int) *serviceRTTSample {
	return &serviceRTTSample{
		rtt: make([]time.Duration, size+1),
	}
}

func (s *serviceRTTSample) add(sample time.Duration) {
	s.lock.Lock()
	defer s.lock.Unlock()
	cap := cap(s.rtt)
	s.rtt[s.tail] = sample
	s.tail = (s.tail + 1) % cap
	if s.tail == s.head {
		s.head = (s.head + 1) % cap
	}
}

func (s *serviceRTTSample) average() time.Duration {
	s.lock.RLock()
	defer s.lock.RUnlock()

	cap := cap(s.rtt)
	size := (s.tail - s.head + cap) % cap
	if size == 0 {
		return 0
	}

	var weightedSum, totalWeights float64
	baseWeight := 1.0
	idx := s.head
	for i := 0; i < size; i++ {
		if idx == s.tail {
			break
		}
		rtt := s.rtt[idx]
		idx = (idx + 1) % cap
		// Newer samples are closer to (size-1); older samples closer to 0.
		group := ((cap - 1) - (i + 1)) / sampleGroupSize
		weight := baseWeight * (1 - weightDecay*float64(group))
		weightedSum += float64(rtt) * weight
		totalWeights += weight
	}
	if totalWeights == 0 {
		return 0
	}
	return time.Duration(weightedSum / totalWeights)
}

// InsertWaitList adds a client to the login wait queue and returns its node.
func (r *RateLimiter) InsertWaitList() *WaitNode {
	r.waitLock.Lock()
	defer r.waitLock.Unlock()

	r.waitLen++
	node := &WaitNode{Pos: int(r.waitLen)}
	if r.waitHead == nil {
		r.waitHead = node
		return node
	}
	cur := r.waitHead
	for cur.next != nil {
		cur = cur.next
	}
	cur.next = node
	return node
}

// QuitWaitList removes a client from the login wait queue and renumbers Pos.
func (r *RateLimiter) QuitWaitList(node *WaitNode) {
	if node == nil {
		return
	}
	r.waitLock.Lock()
	defer r.waitLock.Unlock()

	if r.waitHead == nil {
		return
	}
	if r.waitHead == node {
		r.waitHead = node.next
		r.waitLen--
	} else {
		cur := r.waitHead
		for cur.next != nil && cur.next != node {
			cur = cur.next
		}
		if cur.next != nil {
			cur.next = cur.next.next
			r.waitLen--
		}
	}
	for n := node.next; n != nil; n = n.next {
		n.Pos--
	}
}

// WaitListHead returns the first node in the wait queue (nil if empty).
func (r *RateLimiter) WaitListHead() *WaitNode {
	r.waitLock.Lock()
	defer r.waitLock.Unlock()
	return r.waitHead
}
