package base

import (
	"testing"

	"github.com/jekymicro/jekymicro/data"
	rankconst "github.com/jekymicro/jekymicro/rank/internal/const"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
)

func applyTestRankConfig(t *testing.T) {
	t.Helper()
	raw := []byte(`{
		"test-config": {"rankCnt": 5, "showCnt": 3, "lowest": 1, "start": "2023-10-01 00:00:00", "stop": "2023-10-30 00:00:00"}
	}`)
	id, ok := data.GetDataManager().Get("rank.json")
	if !ok {
		t.Fatal("rank.json data handler not found")
	}
	if err := id.Apply(raw); err != nil {
		t.Fatalf("apply test config: %v", err)
	}
}

func TestNewMessageHandlers(t *testing.T) {
	handlers := newMessageHandlers()
	expected := []string{
		string(rune(rankconst.QueryTypeRankList)),
		string(rune(rankconst.QueryTypeGetMyRank)),
		string(rune(rankconst.QueryTypeStatus)),
		string(rune(rankconst.QueryTypeAddScore)),
		string(rune(rankconst.QueryTypeSetScore)),
		string(rune(rankconst.QueryTypeSetScoreWhenHigher)),
		string(rune(rankconst.QueryTypeSetScoreWhenHigherWithTime)),
		string(rune(rankconst.QueryTypeBatchQuery)),
		"stop",
	}
	for _, key := range expected {
		if _, ok := handlers[key]; !ok {
			t.Errorf("missing handler for %s", key)
		}
	}
}

func TestHandleRankList(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	// insert some items
	rank.rankList.Insert(&Item{rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1, Timestamp: 1}})
	rank.rankList.Insert(&Item{rankmodel.RankItem{ID: "b", Score: 200, ScoreTime: 1, Timestamp: 1}})
	rank.rankList.Insert(&Item{rankmodel.RankItem{ID: "c", Score: 150, ScoreTime: 1, Timestamp: 1}})

	req := rankmodel.RankListReq{From: 1, To: 2, Period: 0}
	resp, err := handleRankList(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rankResp := resp.(rankmodel.RankListResp)
	if len(rankResp.Items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(rankResp.Items))
	}
	if rankResp.Items[0].Score != 200 {
		t.Errorf("expected first item score 200, got %d", rankResp.Items[0].Score)
	}
	if rankResp.Items[1].Score != 150 {
		t.Errorf("expected second item score 150, got %d", rankResp.Items[1].Score)
	}
}

func TestHandleRankListPreviousPeriod(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	rank.lastRankList.Insert(&Item{rankmodel.RankItem{ID: "x", Score: 50, ScoreTime: 1, Timestamp: 1}})

	req := rankmodel.RankListReq{From: 1, To: 1, Period: -1}
	resp, err := handleRankList(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	rankResp := resp.(rankmodel.RankListResp)
	if len(rankResp.Items) != 1 {
		t.Fatalf("expected 1 item, got %d", len(rankResp.Items))
	}
	if rankResp.Items[0].Score != 50 {
		t.Errorf("expected score 50, got %d", rankResp.Items[0].Score)
	}
	if rankResp.Status != rankconst.StatusShowing {
		t.Errorf("expected status Showing for previous period, got %d", rankResp.Status)
	}
}

func TestHandleRankListNotRunning(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	rank.status = rankconst.StatusClosed
	req := rankmodel.RankListReq{From: 1, To: 1}
	resp, err := handleRankList(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != nil {
		t.Errorf("expected nil response when not running, got %v", resp)
	}
}

func TestHandleGetMyRank(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	rank.rankList.Insert(&Item{rankmodel.RankItem{ID: "me", Score: 300, ScoreTime: 1, Timestamp: 1}})

	req := rankmodel.GetMyRankReq{ID: "me"}
	resp, err := handleGetMyRank(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	myRank := resp.(rankmodel.GetMyRankResp)
	if myRank.Rank != 1 {
		t.Errorf("expected rank 1, got %d", myRank.Rank)
	}
	if myRank.Score != 300 {
		t.Errorf("expected score 300, got %d", myRank.Score)
	}
}

func TestHandleGetMyRankNotFound(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	req := rankmodel.GetMyRankReq{ID: "nobody"}
	resp, err := handleGetMyRank(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	myRank := resp.(rankmodel.GetMyRankResp)
	if myRank.Rank != 0 || myRank.Score != 0 {
		t.Errorf("expected zero rank and score, got %+v", myRank)
	}
}

func TestHandleStatus(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	resp, err := handleStatus(rank, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	status := resp.(rankmodel.StatusResp)
	if status.Status != rankconst.StatusOpening {
		t.Errorf("expected status Opening, got %d", status.Status)
	}
	if status.Period != 2 {
		t.Errorf("expected period 2, got %d", status.Period)
	}
}

func TestHandleStatusClosed(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	rank.status = rankconst.StatusClosed
	resp, err := handleStatus(rank, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	status := resp.(rankmodel.StatusResp)
	if status.Status != rankconst.StatusClosed {
		t.Errorf("expected status Closed, got %d", status.Status)
	}
}

func TestHandleAddScore(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	req := rankmodel.ScoreReq{ID: "p1", Score: 100}
	resp, err := handleAddScore(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp := resp.(rankmodel.ScoreResp)
	if scoreResp.Rank != 1 {
		t.Errorf("expected rank 1, got %d", scoreResp.Rank)
	}
	if scoreResp.Score != 100 {
		t.Errorf("expected score 100, got %d", scoreResp.Score)
	}

	// add again
	req2 := rankmodel.ScoreReq{ID: "p1", Score: 50}
	resp2, err := handleAddScore(rank, req2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp2 := resp2.(rankmodel.ScoreResp)
	if scoreResp2.Score != 50 {
		t.Errorf("expected returned score 50, got %d", scoreResp2.Score)
	}
	// total score should be 150
	val, ok := rank.rankList.Get("p1")
	if !ok {
		t.Fatalf("expected item p1 to exist")
	}
	item := val.(*Item)
	if item.Score != 150 {
		t.Errorf("expected total score 150, got %d", item.Score)
	}
}

func TestHandleSetScore(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	req := rankmodel.ScoreReq{ID: "p1", Score: 100}
	resp, err := handleSetScore(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp := resp.(rankmodel.ScoreResp)
	if scoreResp.Rank != 1 {
		t.Errorf("expected rank 1, got %d", scoreResp.Rank)
	}
	// set lower score
	req2 := rankmodel.ScoreReq{ID: "p1", Score: 50}
	resp2, err := handleSetScore(rank, req2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp2 := resp2.(rankmodel.ScoreResp)
	if scoreResp2.Rank != 1 {
		t.Errorf("expected rank 1 after set lower, got %d", scoreResp2.Rank)
	}
	val, _ := rank.rankList.Get("p1")
	item := val.(*Item)
	if item.Score != 50 {
		t.Errorf("expected score 50, got %d", item.Score)
	}
}

func TestHandleSetScoreWhenHigher(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	req := rankmodel.ScoreReq{ID: "p1", Score: 100}
	resp, err := handleSetScoreWhenHigher(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp := resp.(rankmodel.ScoreResp)
	if scoreResp.Rank != 1 || scoreResp.Score != 100 {
		t.Errorf("unexpected resp: %+v", scoreResp)
	}

	// try lower score
	req2 := rankmodel.ScoreReq{ID: "p1", Score: 50}
	resp2, err := handleSetScoreWhenHigher(rank, req2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp2 := resp2.(rankmodel.ScoreResp)
	if scoreResp2.Score != 100 {
		t.Errorf("expected existing score 100, got %d", scoreResp2.Score)
	}

	// try higher score
	req3 := rankmodel.ScoreReq{ID: "p1", Score: 200}
	resp3, err := handleSetScoreWhenHigher(rank, req3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp3 := resp3.(rankmodel.ScoreResp)
	if scoreResp3.Score != 200 {
		t.Errorf("expected new score 200, got %d", scoreResp3.Score)
	}
}

func TestHandleSetScoreWithTimeWhenHigher(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	req := rankmodel.ScoreReq{ID: "p1", Score: 100, ScoreTime: 10}
	resp, err := handleSetScoreWithTimeWhenHigher(rank, req)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp := resp.(rankmodel.ScoreResp)
	if scoreResp.Rank != 1 || scoreResp.Score != 100 {
		t.Errorf("unexpected resp: %+v", scoreResp)
	}

	// same score but earlier time -> should update
	req2 := rankmodel.ScoreReq{ID: "p1", Score: 100, ScoreTime: 5}
	resp2, err := handleSetScoreWithTimeWhenHigher(rank, req2)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp2 := resp2.(rankmodel.ScoreResp)
	if scoreResp2.Score != 100 {
		t.Errorf("expected score 100 after update, got %d", scoreResp2.Score)
	}
	val, _ := rank.rankList.Get("p1")
	item := val.(*Item)
	if item.ScoreTime != 5 {
		t.Errorf("expected ScoreTime 5, got %f", item.ScoreTime)
	}

	// same score but later time -> should not update
	req3 := rankmodel.ScoreReq{ID: "p1", Score: 100, ScoreTime: 20}
	resp3, err := handleSetScoreWithTimeWhenHigher(rank, req3)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	scoreResp3 := resp3.(rankmodel.ScoreResp)
	if scoreResp3.Score != 100 {
		t.Errorf("expected score 100, got %d", scoreResp3.Score)
	}
	val, _ = rank.rankList.Get("p1")
	item = val.(*Item)
	if item.ScoreTime != 5 {
		t.Errorf("expected ScoreTime still 5, got %f", item.ScoreTime)
	}
}

func TestHandleBatchQuery(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	queries := []Message{
		{Type: string(rune(rankconst.QueryTypeStatus)), Args: nil},
		{Type: string(rune(rankconst.QueryTypeRankList)), Args: rankmodel.RankListReq{From: 1, To: 1}},
	}
	resp, err := handleBatchQuery(rank, queries)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	batchResp := resp.([][]byte)
	if len(batchResp) != 2 {
		t.Fatalf("expected 2 responses, got %d", len(batchResp))
	}
	if batchResp[0] == nil {
		t.Errorf("expected non-nil first response")
	}
	if batchResp[1] == nil {
		t.Errorf("expected non-nil second response")
	}
}

func TestHandleStop(t *testing.T) {
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	resp, err := handleStop(rank, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if resp != nil {
		t.Errorf("expected nil response for stop, got %v", resp)
	}
}

func TestCheckRankCnt(t *testing.T) {
	applyTestRankConfig(t)
	rank := NewLogicRank("test-rank", "test-config", 1, nil)
	for i := 0; i < 10; i++ {
		rank.rankList.Insert(&Item{rankmodel.RankItem{ID: string(rune('a' + i)), Score: uint64(100 + i), ScoreTime: 1, Timestamp: 1}})
	}
	if rank.rankList.Len() != 10 {
		t.Fatalf("expected 10 items, got %d", rank.rankList.Len())
	}
	// test-config rankCnt is 5, so checkRankCnt should trim to 5
	checkRankCnt(rank)
	if rank.rankList.Len() != 5 {
		t.Errorf("expected 5 items after trim, got %d", rank.rankList.Len())
	}
}
