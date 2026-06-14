package manager

import "github.com/jekymicro/jekymicro/user/internal/hashutil"

// Hasher maps a string to a uint64 hash.
type Hasher interface {
	Sum64(data string) uint64
}

type fnv64a struct{}

func (fnv64a) Sum64(data string) uint64 {
	return hashutil.Sum64(data)
}

// NewDefaultHasher returns an FNV-1a hasher backed by a sync.Pool.
func NewDefaultHasher() Hasher { return fnv64a{} }
