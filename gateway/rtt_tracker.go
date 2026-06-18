package gateway

import (
	"sync"
	"time"
)

const defaultSampleSize = 100
const sampleGroupSize = 10
const weightDecay = 0.07

// RTTTracker maintains per-backend round-trip-time samples and answers
// overload queries. It is the RTT-sampling half of the legacy RateLimiter.
//
// It uses a sync.Map so that AverageRTT/ShouldDrop reads do not contend with
// each other or with AddRTT writes across different backend addresses.
type RTTTracker struct {
	services sync.Map // string -> *serviceRTTSample
}

// NewRTTTracker creates an empty RTT tracker.
func NewRTTTracker() *RTTTracker {
	return &RTTTracker{}
}

// HasService reports whether an RTT sample series exists for addr.
func (r *RTTTracker) HasService(addr string) bool {
	_, ok := r.services.Load(addr)
	return ok
}

// AllServices returns a snapshot of all addresses being tracked.
func (r *RTTTracker) AllServices() map[string]struct{} {
	out := make(map[string]struct{})
	r.services.Range(func(key, value any) bool {
		out[key.(string)] = struct{}{}
		return true
	})
	return out
}

// AllServiceAddrs returns a snapshot of all tracked addresses as a slice.
// It is allocation-cheaper than AllServices() and is preferred by RTTSelector.
func (r *RTTTracker) AllServiceAddrs() []string {
	var out []string
	r.services.Range(func(key, value any) bool {
		out = append(out, key.(string))
		return true
	})
	return out
}

// DelService removes the RTT tracking for addr.
func (r *RTTTracker) DelService(addr string) {
	r.services.Delete(addr)
}

// AddRTT records a round-trip sample for the given backend address.
func (r *RTTTracker) AddRTT(addr string, sample time.Duration) {
	svc, _ := r.services.LoadOrStore(addr, newServiceRTTSample(defaultSampleSize))
	svc.(*serviceRTTSample).add(sample)
}

// AverageRTT returns the weighted average RTT for addr, or 0 if unknown.
func (r *RTTTracker) AverageRTT(addr string) time.Duration {
	if v, ok := r.services.Load(addr); ok {
		return v.(*serviceRTTSample).average()
	}
	return 0
}

// ShouldDrop returns true if addr's weighted average RTT exceeds
// timeout*threshold. It is used as a soft overload discard rule.
func (r *RTTTracker) ShouldDrop(addr string, timeout time.Duration, threshold float64) bool {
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

// average computes a weighted mean where newer samples receive higher weight.
// Samples are grouped into buckets of sampleGroupSize; each older bucket is
// discounted by weightDecay relative to the next newer bucket.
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
