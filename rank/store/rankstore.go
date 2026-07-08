package rankstore

import (
	"encoding/base64"
	"fmt"
	"os"
	"sort"
	"strings"
	"sync"

	"github.com/jekymicro/jekymicro/db/store"
	rankcodec "github.com/jekymicro/jekymicro/rank/internal/codec"
	"github.com/jekymicro/jekymicro/rank/internal/dispatch"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
)

// Store defines the persistence operations for rank period data.
type Store interface {
	LoadAll() ([]dispatch.PeriodRank, error)
	Load(rankID string) (rankmodel.DBSaveRank, error)
	Save(rankID string, rank rankmodel.DBSaveRank) error
	Close() error
}

type fileStore struct {
	fs      *store.FileStore
	dataDir string
	keys    map[string]struct{}
	mu      sync.RWMutex
}

// NewFileStore creates a Store backed by db/store.FileStore.
func NewFileStore(dataDir string) (Store, error) {
	fs, err := store.NewFileStore(dataDir)
	if err != nil {
		return nil, err
	}

	s := &fileStore{
		fs:      fs,
		dataDir: dataDir,
		keys:    make(map[string]struct{}),
	}

	// Populate keys from existing data files so LoadAll can see them
	// even before the async FileStore flush completes.
	entries, err := os.ReadDir(dataDir)
	if err != nil {
		_ = fs.Close()
		return nil, fmt.Errorf("store: read data dir failed: %w", err)
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".dat") {
			continue
		}
		key, err := decodeKey(strings.TrimSuffix(entry.Name(), ".dat"))
		if err != nil {
			continue // skip malformed filenames
		}
		s.keys[key] = struct{}{}
	}

	return s, nil
}

// Save persists a DBSaveRank under the key "rank:"+rankID.
func (s *fileStore) Save(rankID string, rank rankmodel.DBSaveRank) error {
	data, err := rankcodec.Marshal(rank)
	if err != nil {
		return err
	}

	key := "rank:" + rankID
	if err := s.fs.Set(key, data); err != nil {
		return err
	}

	s.mu.Lock()
	s.keys[key] = struct{}{}
	s.mu.Unlock()

	return nil
}

// Load retrieves and unmarshals a DBSaveRank for the given rankID.
func (s *fileStore) Load(rankID string) (rankmodel.DBSaveRank, error) {
	var result rankmodel.DBSaveRank
	key := "rank:" + rankID

	data, err := s.fs.Get(key)
	if err != nil {
		return result, err
	}

	if err := rankcodec.Unmarshal(data, &result); err != nil {
		return result, err
	}

	return result, nil
}

// LoadAll returns every persisted rank record with the "rank:" prefix.
func (s *fileStore) LoadAll() ([]dispatch.PeriodRank, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	keys := make([]string, 0, len(s.keys))
	for key := range s.keys {
		if strings.HasPrefix(key, "rank:") {
			keys = append(keys, key)
		}
	}

	sort.Strings(keys)

	result := make([]dispatch.PeriodRank, 0, len(keys))
	for _, key := range keys {
		data, err := s.fs.Get(key)
		if err != nil {
			return nil, fmt.Errorf("store: load key %q failed: %w", key, err)
		}

		var dbRank rankmodel.DBSaveRank
		if err := rankcodec.Unmarshal(data, &dbRank); err != nil {
			return nil, fmt.Errorf("store: unmarshal key %q failed: %w", key, err)
		}

		rankID := strings.TrimPrefix(key, "rank:")
		result = append(result, dispatch.PeriodRank{
			RankID:       rankID,
			RankConfigID: rankID, // MVP: RankConfigID same as RankID
			DBSaveRank:   dbRank,
		})
	}

	return result, nil
}

// Close shuts down the underlying FileStore.
func (s *fileStore) Close() error {
	return s.fs.Close()
}

func decodeKey(name string) (string, error) {
	b, err := base64.URLEncoding.DecodeString(name)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
