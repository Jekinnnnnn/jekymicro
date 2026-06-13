package session

import "sync/atomic"

type Status uint32

const (
	StatusInit Status = iota
	StatusListening
	StatusChangingConn
	StatusClosing
	StatusSleep
)

// StateMachine packs epoch (high 32) and status (low 32) into one atomic uint64.
type StateMachine struct {
	tag atomic.Uint64
}

func NewStateMachine() *StateMachine {
	sm := &StateMachine{}
	sm.tag.Store(pack(1, StatusInit))
	return sm
}

func pack(epoch uint32, status Status) uint64 {
	return (uint64(epoch) << 32) | uint64(status)
}

func unpack(tag uint64) (uint32, Status) {
	return uint32(tag >> 32), Status(tag & 0xffffffff)
}

// Transition attempts a CAS from `from` to `to`. It returns the resulting epoch
// on success and fails if the status is not `from`. Transitioning to Sleep bumps
// the epoch so a recycled session gets a fresh identity.
func (sm *StateMachine) Transition(from, to Status) (epoch uint32, ok bool) {
	for {
		cur := sm.tag.Load()
		ep, st := unpack(cur)
		if st != from {
			return ep, false
		}
		next := pack(ep, to)
		if to == StatusSleep {
			next = pack(ep+1, to)
		}
		if sm.tag.CompareAndSwap(cur, next) {
			newEp, _ := unpack(next)
			return newEp, true
		}
	}
}

// Force sets the status regardless of the current status. It returns the old
// status and the resulting epoch. Sleep bumps the epoch.
func (sm *StateMachine) Force(to Status) (old Status, epoch uint32) {
	for {
		cur := sm.tag.Load()
		ep, st := unpack(cur)
		next := pack(ep, to)
		if to == StatusSleep {
			next = pack(ep+1, to)
		}
		if sm.tag.CompareAndSwap(cur, next) {
			newEp, _ := unpack(next)
			return st, newEp
		}
	}
}

func (sm *StateMachine) Epoch() uint32 {
	ep, _ := unpack(sm.tag.Load())
	return ep
}

func (sm *StateMachine) Status() Status {
	_, st := unpack(sm.tag.Load())
	return st
}
