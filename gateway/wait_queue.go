package gateway

import "sync"

// WaitNode represents a client waiting for an available backend.
type WaitNode struct {
	Pos  int
	next *WaitNode
}

// WaitQueue is a FIFO queue of clients waiting for an available backend. It is
// the login-wait-list half of the legacy RateLimiter.
type WaitQueue struct {
	lock sync.RWMutex
	head *WaitNode
	len  uint32
}

// NewWaitQueue creates an empty wait queue.
func NewWaitQueue() *WaitQueue {
	return &WaitQueue{}
}

// Len returns the number of nodes in the queue.
func (q *WaitQueue) Len() uint32 {
	q.lock.RLock()
	defer q.lock.RUnlock()
	return q.len
}

// Head returns the first node in the queue (nil if empty).
func (q *WaitQueue) Head() *WaitNode {
	q.lock.RLock()
	defer q.lock.RUnlock()
	return q.head
}

// Insert adds a client to the end of the queue and returns its node.
func (q *WaitQueue) Insert() *WaitNode {
	q.lock.Lock()
	defer q.lock.Unlock()

	q.len++
	node := &WaitNode{Pos: int(q.len)}
	if q.head == nil {
		q.head = node
		return node
	}
	cur := q.head
	for cur.next != nil {
		cur = cur.next
	}
	cur.next = node
	return node
}

// Quit removes a client from the queue and renumbers the Pos of later nodes.
func (q *WaitQueue) Quit(node *WaitNode) {
	if node == nil {
		return
	}
	q.lock.Lock()
	defer q.lock.Unlock()

	if q.head == nil {
		return
	}
	if q.head == node {
		q.head = node.next
		q.len--
	} else {
		cur := q.head
		for cur.next != nil && cur.next != node {
			cur = cur.next
		}
		if cur.next != nil {
			cur.next = cur.next.next
			q.len--
		}
	}
	for n := node.next; n != nil; n = n.next {
		n.Pos--
	}
}
