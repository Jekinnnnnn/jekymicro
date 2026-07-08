package base

import (
	"testing"
	"time"

	"github.com/jekymicro/jekymicro/rank/internal/rankconst"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	"github.com/jekymicro/jekymicro/pool"

	"github.com/stretchr/testify/assert"
)

func init() {
	_ = pool.Init(10)
}

func TestNewLogicRank(t *testing.T) {
	rank := NewLogicRank("r1", "cfg1", 5, nil)
	assert.NotNil(t, rank)
	assert.Equal(t, "r1", rank.GetRankID())
	assert.Equal(t, "cfg1", rank.GetRankConfigID())
	assert.Equal(t, 5, rank.GetPeriod())
	assert.Equal(t, uint32(rankconst.StatusOpening), rank.GetStatus())
	assert.NotNil(t, rank.GetRankList())
	assert.NotNil(t, rank.GetLastRankList())
}

func TestGetSaveDBRank(t *testing.T) {
	rank := NewLogicRank("r1", "cfg1", 1, nil)
	rank.rankList.Insert(&Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100}})
	rank.rankList.Insert(&Item{RankItem: rankmodel.RankItem{ID: "b", Score: 90}})
	rank.lastRankList.Insert(&Item{RankItem: rankmodel.RankItem{ID: "c", Score: 80}})

	db := GetSaveDBRank(rank)
	assert.Equal(t, 1, db.Period)
	assert.Len(t, db.List, 2)
	assert.Len(t, db.LastList, 1)
}

func TestOnTick(t *testing.T) {
	rank := NewLogicRank("r1", "cfg1", 1, nil)
	rank.status.Store(rankconst.StatusOpening)
	rank.saveTick.Store(2)

	onTick(rank)
	assert.Equal(t, int32(1), rank.saveTick.Load())

	onTick(rank)
	assert.Equal(t, int32(defaultSaveIntervalTicks), rank.saveTick.Load())
}

func TestGoNextRound(t *testing.T) {
	rank := NewLogicRank("r1", "test-daily", 0, nil)
	now := time.Now()
	// Without a real data config, GoNextRound will fail and close the rank.
	ok := GoNextRound(rank, true, now)
	assert.False(t, ok)
	assert.Equal(t, uint32(rankconst.StatusClosed), rank.GetStatus())
}

func TestCheckNewRound(t *testing.T) {
	rank := NewLogicRank("r1", "missing-cfg", 0, nil)
	expired, _ := CheckNewRound(rank, true)
	assert.False(t, expired) // config missing -> early return, no change
}

func TestBeforeStop(t *testing.T) {
	rank := NewLogicRank("r1", "cfg1", 1, nil)
	beforeStop(rank)

	// Verify closeCh is closed by attempting a non-blocking receive.
	select {
	case <-rank.closeCh:
		// ok
	default:
		t.Fatal("expected closeCh to be closed")
	}

	// After Release, the SortedSet pointers are still non-nil and valid.
	assert.NotNil(t, rank.GetRankList())
	assert.NotNil(t, rank.GetLastRankList())
}

func TestGoNextRoundSuccess(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("r1", "test-config", 0, nil)

	// Seed current rank list with items.
	rank.rankList.Insert(&Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1, Timestamp: 1}})
	rank.rankList.Insert(&Item{RankItem: rankmodel.RankItem{ID: "b", Score: 90, ScoreTime: 1, Timestamp: 1}})

	// Advance to next round on a valid day inside the config range.
	now := mustParse("2006-01-02 15:04:05", "2023-10-02 06:00:00")
	ok := GoNextRound(rank, true, now)
	assert.True(t, ok)
	assert.Equal(t, uint32(rankconst.StatusOpening), rank.GetStatus())
	assert.Equal(t, 1, rank.GetPeriod())

	// Previous period's list should have become lastRankList.
	assert.Len(t, rank.GetLastRankList(), 2)
	assert.Len(t, rank.GetRankList(), 0)

	// Verify lastRankList retains the correct ordering.
	val, found := rank.lastRankList.Get("a")
	assert.True(t, found)
	assert.Equal(t, uint64(100), val.(*Item).Score)
}

func mustParse(layout, s string) time.Time {
	t, err := time.ParseInLocation(layout, s, time.UTC)
	if err != nil {
		panic(err)
	}
	return t
}


func TestMainLoopLifecycle(t *testing.T) {
	rank := NewLogicRank("r1", "cfg1", 1, nil)
	go mainLoop(rank)
	// Give mainLoop a moment to start.
	time.Sleep(50 * time.Millisecond)

	// Send a message and wait for response.
	resp := make(chan interface{}, 1)
	msg := Message{Type: "ping", Response: resp}
	rank.rankCh <- msg
	select {
	case <-resp:
		// ok
	case <-time.After(time.Second):
		t.Fatal("message response timeout")
	}

	// Trigger close.
	beforeStop(rank)
	// After beforeStop, closeCh is closed; mainLoop should exit.
	// Give it a moment.
	time.Sleep(50 * time.Millisecond)
}
