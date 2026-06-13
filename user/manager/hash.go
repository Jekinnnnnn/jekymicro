package manager

import "hash/fnv"

// Hasher maps a string to a uint64 hash.
type Hasher interface {
	Sum64(data string) uint64
}

type fnv64a struct{}

func (fnv64a) Sum64(data string) uint64 {
	h := fnv.New64a()
	h.Write([]byte(data))
	return h.Sum64()
}

// NewDefaultHasher returns an FNV-1a hasher.
func NewDefaultHasher() Hasher { return fnv64a{} }
