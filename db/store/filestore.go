package store

import (
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
)

// writeOp represents a single asynchronous write operation.
type writeOp struct {
	key   string
	value []byte
	op    string // "set" or "delete"
}

// FileStore is a file-backed key-value store with read/write separation.
// Reads are served from an in-memory cache; writes are applied to the cache
// immediately and flushed to disk asynchronously via a background goroutine.
type FileStore struct {
	dataDir string
	cache   map[string][]byte
	rw      sync.RWMutex
	writeCh chan writeOp
	wg      sync.WaitGroup
	closeCh chan struct{}
	closeOnce sync.Once
}

// NewFileStore creates a FileStore and loads existing data from disk.
func NewFileStore(dataDir string) (*FileStore, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, fmt.Errorf("store: create data dir failed: %w", err)
	}

	s := &FileStore{
		dataDir: dataDir,
		cache:   make(map[string][]byte),
		writeCh: make(chan writeOp, 1024),
		closeCh: make(chan struct{}),
	}

	if err := s.loadAll(); err != nil {
		return nil, fmt.Errorf("store: load existing data failed: %w", err)
	}

	s.wg.Add(1)
	go s.writeLoop()

	return s, nil
}

// loadAll scans dataDir and loads all .dat files into the memory cache.
func (s *FileStore) loadAll() error {
	entries, err := os.ReadDir(s.dataDir)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".dat") {
			continue
		}
		key, err := decodeKey(strings.TrimSuffix(entry.Name(), ".dat"))
		if err != nil {
			continue // skip malformed files
		}
		data, err := os.ReadFile(filepath.Join(s.dataDir, entry.Name()))
		if err != nil {
			continue
		}
		s.cache[key] = data
	}
	return nil
}

// Get retrieves a value from the memory cache (read path, no file IO).
func (s *FileStore) Get(key string) ([]byte, error) {
	s.rw.RLock()
	defer s.rw.RUnlock()

	val, ok := s.cache[key]
	if !ok {
		return nil, fmt.Errorf("store: key %q not found", key)
	}
	return val, nil
}

// Set writes a key-value pair to the memory cache and enqueues an async disk flush.
func (s *FileStore) Set(key string, value []byte) error {
	s.rw.Lock()
	s.cache[key] = value
	s.rw.Unlock()

	select {
	case s.writeCh <- writeOp{key: key, value: value, op: "set"}:
		return nil
	default:
		return fmt.Errorf("store: write channel full")
	}
}

// Delete removes a key from the memory cache and enqueues an async disk deletion.
func (s *FileStore) Delete(key string) error {
	s.rw.Lock()
	delete(s.cache, key)
	s.rw.Unlock()

	select {
	case s.writeCh <- writeOp{key: key, op: "delete"}:
		return nil
	default:
		return fmt.Errorf("store: write channel full")
	}
}

// Close gracefully shuts down the background writer. Safe to call multiple times.
func (s *FileStore) Close() error {
	s.closeOnce.Do(func() {
		close(s.closeCh)
	})
	s.wg.Wait()
	return nil
}

// writeLoop runs in a background goroutine and flushes writes to disk.
func (s *FileStore) writeLoop() {
	defer s.wg.Done()
	for {
		select {
		case op, ok := <-s.writeCh:
			if !ok {
				return
			}
			s.handleWriteOp(op)
		case <-s.closeCh:
			// Drain remaining ops before exit.
			for {
				select {
				case op := <-s.writeCh:
					s.handleWriteOp(op)
				default:
					return
				}
			}
		}
	}
}

func (s *FileStore) handleWriteOp(op writeOp) {
	filename := filepath.Join(s.dataDir, encodeKey(op.key)+".dat")
	switch op.op {
	case "set":
		if err := os.WriteFile(filename, op.value, 0644); err != nil {
			// Silent drop; production may add logging hook.
			_ = err
		}
	case "delete":
		_ = os.Remove(filename)
	}
}

// encodeKey turns an arbitrary key into a filesystem-safe string.
func encodeKey(key string) string {
	return base64.URLEncoding.EncodeToString([]byte(key))
}

// decodeKey reverses encodeKey.
func decodeKey(name string) (string, error) {
	b, err := base64.URLEncoding.DecodeString(name)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
