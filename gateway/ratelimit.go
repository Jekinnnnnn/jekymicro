package gateway

import "time"

// RateLimiter tracks per-backend RTT samples and a login wait queue.
//
// Deprecated: this type is a compatibility facade. New code should use
// RTTTracker for RTT sampling and WaitQueue for the login wait list directly.
type RateLimiter struct {
	tracker *RTTTracker
	queue   *WaitQueue
}

// NewRateLimiter creates an empty rate limiter.
func NewRateLimiter() *RateLimiter {
	return &RateLimiter{
		tracker: NewRTTTracker(),
		queue:   NewWaitQueue(),
	}
}

// HasService reports whether an RTT sample series exists for addr.
func (r *RateLimiter) HasService(addr string) bool {
	return r.tracker.HasService(addr)
}

// AllServices returns a snapshot of all addresses being tracked.
func (r *RateLimiter) AllServices() map[string]struct{} {
	return r.tracker.AllServices()
}

// AllServiceAddrs returns a snapshot of all tracked addresses as a slice.
func (r *RateLimiter) AllServiceAddrs() []string {
	return r.tracker.AllServiceAddrs()
}

// DelService removes the RTT tracking for addr.
func (r *RateLimiter) DelService(addr string) {
	r.tracker.DelService(addr)
}

// AddRTT records a round-trip sample for the given backend address.
func (r *RateLimiter) AddRTT(addr string, sample time.Duration) {
	r.tracker.AddRTT(addr, sample)
}

// AverageRTT returns the weighted average RTT for addr, or 0 if unknown.
func (r *RateLimiter) AverageRTT(addr string) time.Duration {
	return r.tracker.AverageRTT(addr)
}

// ShouldDrop returns true if addr's weighted average RTT exceeds
// timeout*threshold. It is used as a soft overload discard rule.
func (r *RateLimiter) ShouldDrop(addr string, timeout time.Duration, threshold float64) bool {
	return r.tracker.ShouldDrop(addr, timeout, threshold)
}

// InsertWaitList adds a client to the login wait queue and returns its node.
func (r *RateLimiter) InsertWaitList() *WaitNode {
	return r.queue.Insert()
}

// QuitWaitList removes a client from the login wait queue and renumbers Pos.
func (r *RateLimiter) QuitWaitList(node *WaitNode) {
	r.queue.Quit(node)
}

// WaitListHead returns the first node in the wait queue (nil if empty).
func (r *RateLimiter) WaitListHead() *WaitNode {
	return r.queue.Head()
}
