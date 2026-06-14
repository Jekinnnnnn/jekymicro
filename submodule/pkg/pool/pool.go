package pool

import (
	ants "github.com/panjf2000/ants/v2"
)

const (
	DEFAULT_POOL_CAP = 10000
)

var (
	pool *ants.Pool
)

func InitPool(cap int) (err error) {
	pool, err = ants.NewPool(cap, ants.WithNonblocking(true))
	if err != nil {
		return err
	}
	return nil
}

func GetGoroutinePool() *ants.Pool {
	return pool
}

func Submit(f func()) error {
	return pool.Submit(f)
}

func Release() {
	pool.Release()
}
