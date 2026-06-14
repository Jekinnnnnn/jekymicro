// Package hashutil provides a shared, allocation-efficient FNV-1a hasher.
package hashutil

import (
	"hash"
	"hash/fnv"
	"sync"
)

var hasherPool = sync.Pool{
	New: func() interface{} { return fnv.New64a() },
}

// Sum64 returns the FNV-1a 64-bit hash of data, reusing hashers from a pool.
func Sum64(data string) uint64 {
	h := hasherPool.Get().(hash.Hash64)
	defer hasherPool.Put(h)
	h.Reset()
	_, _ = h.Write([]byte(data))
	return h.Sum64()
}
