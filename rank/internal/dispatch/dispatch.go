package dispatch

import (
	"errors"
	"fmt"
	"sync"
	"time"

	rankconst "github.com/jekymicro/jekymicro/rank/internal/rankconst"
	"github.com/jekymicro/jekymicro/rank/internal/base"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	"go.uber.org/zap"
)

// Store is the minimal interface required by the dispatch layer to load
// persisted period ranks.  The full implementation lives in rank/store (Task 8).
type Store interface {
	LoadAll() ([]PeriodRank, error)
	Save(rankID string, rank rankmodel.DBSaveRank) error
}

// PeriodRank represents a single persisted rank record returned by Store.
type PeriodRank struct {
	RankID       string
	RankConfigID string
	DBSaveRank   rankmodel.DBSaveRank
}

// IRank abstracts the creation / restoration of a rank instance.
// In the base_rank MVP only rank type 0 (common user rank) is supported.
type IRank interface {
	InitRank(rankID, rankConfigID string, saveCB func(rankmodel.DBSaveRank) error) (chan base.Message, error)
	Start(rankID, rankConfigID string, ext base.IExtension, dbRank rankmodel.DBSaveRank, saveCB func(rankmodel.DBSaveRank) error) (chan base.Message, error)
}

var (
	rankMu    sync.RWMutex
	rankChMap = make(map[string]chan base.Message)

	rankModule = map[int]IRank{}
	rankStore  Store // set during InitAllRank and used for lazy rank creation
)

func init() {
	// Base_rank MVP: register the common user rank (type 0).
	// The concrete implementation delegates to base.InitRank and base.Start.
	rankModule[0] = baseRankModule{}
}

// baseRankModule is the IRank adapter for the built-in base rank.
type baseRankModule struct{}

func (baseRankModule) InitRank(rankID, rankConfigID string, saveCB func(rankmodel.DBSaveRank) error) (chan base.Message, error) {
	return base.InitRank(rankID, rankConfigID, nil, saveCB)
}

func (baseRankModule) Start(rankID, rankConfigID string, ext base.IExtension, dbRank rankmodel.DBSaveRank, saveCB func(rankmodel.DBSaveRank) error) (chan base.Message, error) {
	return base.Start(rankID, rankConfigID, ext, dbRank, saveCB)
}

const (
	rankStopTimeout  = 5 * time.Second
	rankQueryTimeout = 10 * time.Second
)

// InitAllRank loads all period ranks from store, deduplicates by rankID,
// and starts each rank via its registered module.
func InitAllRank(store Store) error {
	if store == nil {
		return errors.New("store is nil")
	}
	rankStore = store

	list, err := store.LoadAll()
	if err != nil {
		return err
	}

	zap.L().Info("InitAllRank loaded ranks from store", zap.Int("count", len(list)))

	seen := make(map[string]struct{}, len(list))
	for _, pr := range list {
		if _, dup := seen[pr.RankID]; dup {
			zap.L().Warn("InitAllRank duplicate rankID, skipping", zap.String("rankID", pr.RankID))
			continue
		}
		seen[pr.RankID] = struct{}{}

		// For MVP we only support rank type 0 (common user rank).
		module, ok := rankModule[0]
		if !ok {
			continue
		}

		if _, exists := loadRankCh(pr.RankID); exists {
			zap.L().Warn("InitAllRank rankID already exists in rankChMap, skipping", zap.String("rankID", pr.RankID))
			continue
		}

		saveCB := func(save rankmodel.DBSaveRank) error {
			return store.Save(pr.RankID, save)
		}

		ch, err := module.Start(pr.RankID, pr.RankConfigID, nil, pr.DBSaveRank, saveCB)
		if err != nil {
			if errors.Is(err, base.ErrRankExpired) {
				zap.L().Info("InitAllRank rank expired, skipping",
					zap.String("rankID", pr.RankID),
					zap.String("rankConfigID", pr.RankConfigID),
				)
				continue
			}
			return err
		}
		if ch != nil {
			storeRankCh(pr.RankID, ch)
		}
	}
	return nil
}

// CloseAllRank sends a stop message to every running rank and waits for
// acknowledgement, then removes the entry from the map.
func CloseAllRank() {
	// Snapshot the map under the read lock so we can send messages without
	// holding the lock (the rank handler may re-enter the dispatch layer).
	rankMu.RLock()
	snapshot := make(map[string]chan base.Message, len(rankChMap))
	for rankID, ch := range rankChMap {
		snapshot[rankID] = ch
	}
	rankMu.RUnlock()

	for rankID, ch := range snapshot {
		resp := make(chan interface{}, 1)
		select {
		case ch <- base.Message{Type: rankconst.MsgTypeStop, Response: resp}:
			select {
			case <-resp:
				zap.L().Info("CloseAllRank stopped rank", zap.String("rankID", rankID))
			case <-time.After(rankStopTimeout):
				zap.L().Error("CloseAllRank timeout waiting for rank stop response", zap.String("rankID", rankID))
			}
		default:
			zap.L().Error("CloseAllRank could not send stop to rank (channel full or no receiver)", zap.String("rankID", rankID))
		}
		deleteRankCh(rankID)
	}
}

// loadRankCh returns the channel for rankID and whether it exists.
func loadRankCh(rankID string) (chan base.Message, bool) {
	rankMu.RLock()
	defer rankMu.RUnlock()
	ch, ok := rankChMap[rankID]
	return ch, ok
}

// storeRankCh stores a channel for rankID.
func storeRankCh(rankID string, ch chan base.Message) {
	rankMu.Lock()
	defer rankMu.Unlock()
	rankChMap[rankID] = ch
}

// deleteRankCh removes a channel for rankID.
func deleteRankCh(rankID string) {
	rankMu.Lock()
	defer rankMu.Unlock()
	delete(rankChMap, rankID)
}

// DisConnectRank removes a rank's message channel from the dispatch map.
// Typically called when a rank has expired or been explicitly closed.
func DisConnectRank(rankID string) {
	deleteRankCh(rankID)
}

// getRankMessageChannel returns the existing channel for rankID or lazily
// creates one via the registered module (InitRank).
func getRankMessageChannel(rankID, rankConfigID string, store Store) (chan base.Message, error) {
	if ch, ok := loadRankCh(rankID); ok {
		return ch, nil
	}

	rankMu.Lock()
	defer rankMu.Unlock()

	// double-check after acquiring lock
	if ch, ok := rankChMap[rankID]; ok {
		return ch, nil
	}

	module, ok := rankModule[0]
	if !ok {
		return nil, errors.New("rank miss handler")
	}

	var saveCB func(rankmodel.DBSaveRank) error
	if store != nil {
		saveCB = func(save rankmodel.DBSaveRank) error {
			return store.Save(rankID, save)
		}
	}

	newCh, err := module.InitRank(rankID, rankConfigID, saveCB)
	if err != nil {
		return nil, err
	}
	rankChMap[rankID] = newCh
	return newCh, nil
}

// QueryRank sends a single typed message to the rank and waits for the
// response.  The caller is responsible for type-asserting the result.
func QueryRank(rankID, rankConfigID, msgType string, args interface{}) (interface{}, error) {
	ch, err := getRankMessageChannel(rankID, rankConfigID, rankStore)
	if err != nil {
		return nil, err
	}

	resp := make(chan interface{}, 1)
	ch <- base.Message{Type: msgType, Args: args, Response: resp}
	select {
	case res := <-resp:
		return res, nil
	case <-time.After(rankQueryTimeout):
		return nil, fmt.Errorf("rank query timeout: %s", rankID)
	}
}

// BatchQueryRank sends a batch of messages to the rank and waits for the
// aggregated [][]byte response.
func BatchQueryRank(rankID, rankConfigID string, msgs []base.Message) ([][]byte, error) {
	ch, err := getRankMessageChannel(rankID, rankConfigID, rankStore)
	if err != nil {
		return nil, err
	}

	resp := make(chan interface{}, 1)
	ch <- base.Message{Type: rankconst.MsgTypeBatchQuery, Args: msgs, Response: resp}
	select {
	case raw := <-resp:
		if raw == nil {
			return nil, fmt.Errorf("batch query rank=%s returned nil", rankID)
		}
		return raw.([][]byte), nil
	case <-time.After(rankQueryTimeout):
		return nil, fmt.Errorf("rank batch query timeout: %s", rankID)
	}
}
