package dispatch

import (
	"testing"

	"github.com/jekymicro/jekymicro/pool"
	"github.com/jekymicro/jekymicro/rank/internal/base"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/zap"
)

func init() {
	logger, _ := zap.NewDevelopment()
	zap.ReplaceGlobals(logger)
}

type fakeStore struct {
	ranks []PeriodRank
	err   error
}

func (f *fakeStore) LoadAll() ([]PeriodRank, error) {
	if f.err != nil {
		return nil, f.err
	}
	return f.ranks, nil
}

func (f *fakeStore) Save(rankID string, rank rankmodel.DBSaveRank) error {
	return nil
}

func TestInitAllRank_NilStore(t *testing.T) {
	err := InitAllRank(nil)
	require.Error(t, err)
	assert.Equal(t, "store is nil", err.Error())
}

func TestInitAllRank_LoadError(t *testing.T) {
	store := &fakeStore{err: assert.AnError}
	err := InitAllRank(store)
	require.Error(t, err)
}

func TestInitAllRank_Empty(t *testing.T) {
	store := &fakeStore{ranks: []PeriodRank{}}
	err := InitAllRank(store)
	require.NoError(t, err)
}

func TestInitAllRank_DuplicateRankID(t *testing.T) {
	// Init pool so base.Start can submit goroutines.
	require.NoError(t, pool.Init(10))
	defer pool.Release()

	// Reset map for a clean test state.
	rankMu.Lock()
	rankChMap = make(map[string]chan base.Message)
	rankMu.Unlock()

	store := &fakeStore{
		ranks: []PeriodRank{
			{RankID: "rank-1", RankConfigID: "config-a", DBSaveRank: rankmodel.DBSaveRank{Period: 1}},
			{RankID: "rank-1", RankConfigID: "config-b", DBSaveRank: rankmodel.DBSaveRank{Period: 2}},
		},
	}
	err := InitAllRank(store)
	require.NoError(t, err)

	// Only one channel should be stored.
	rankMu.RLock()
	count := len(rankChMap)
	rankMu.RUnlock()
	assert.Equal(t, 1, count)
}

func rankCount() int {
	rankMu.RLock()
	defer rankMu.RUnlock()
	return len(rankChMap)
}

func TestQueryRank_LazyInit(t *testing.T) {
	// Ensure rank does not exist yet.
	DisConnectRank("lazy-rank")

	// We need a valid rankConfigID so base.InitRank succeeds.
	// The data package currently requires rank.json to be loaded via data manager,
	// so for this unit test we rely on the fact that InitRank will fail because
	// the config is missing.  Instead we test the error path.
	_, err := QueryRank("lazy-rank", "missing-config", "status", nil)
	require.Error(t, err)
}

func TestDisConnectRank(t *testing.T) {
	DisConnectRank("nonexistent")
	// Should not panic.
}

func TestCloseAllRank(t *testing.T) {
	// Ensure clean state.
	CloseAllRank()

	// After closing all, map should be empty.
	assert.Equal(t, 0, rankCount())
}

func TestCloseAllRank_RemovesChannel(t *testing.T) {
	// Ensure clean state.
	CloseAllRank()

	// Inject a fake channel with a consumer so the stop message is acknowledged.
	fakeCh := make(chan base.Message, 1)
	rankMu.Lock()
	rankChMap["test-rank"] = fakeCh
	rankMu.Unlock()
	go func() {
		for msg := range fakeCh {
			if msg.Response != nil {
				msg.Response <- nil
			}
		}
	}()

	// Call CloseAllRank.
	CloseAllRank()

	// Verify the channel is removed from the map.
	_, ok := loadRankCh("test-rank")
	assert.False(t, ok, "expected test-rank to be removed from rankChMap")
}

func TestBatchQueryRank_ChannelError(t *testing.T) {
	// Trigger the error path by using a config that will fail in InitRank.
	_, err := BatchQueryRank("batch-rank", "missing-config", nil)
	require.Error(t, err)
}
