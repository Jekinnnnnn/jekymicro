package pool

import (
	"sync"

	"github.com/panjf2000/ants/v2"
)

var (
	globalPool *ants.Pool
	once       sync.Once
)

// Init initializes the global goroutine pool with the given capacity.
func Init(cap int) error {
	var err error
	once.Do(func() {
		globalPool, err = ants.NewPool(cap, ants.WithNonblocking(false))
	})
	return err
}

// Get returns the underlying ants pool.
func Get() *ants.Pool {
	return globalPool
}

// Submit submits a task to the global pool.
func Submit(f func()) error {
	return globalPool.Submit(f)
}

// Release releases the global pool.
func Release() {
	if globalPool != nil {
		globalPool.Release()
	}
}
