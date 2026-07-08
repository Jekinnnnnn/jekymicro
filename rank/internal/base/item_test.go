package base

import (
	"testing"

	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	sortedset "github.com/jekymicro/jekymicro/submodule/pkg/sortedset"
)

var _ sortedset.ISortElement = (*Item)(nil)

func TestItemLessHigherScoreFirst(t *testing.T) {
	a := &Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1.0, Timestamp: 1}}
	b := &Item{RankItem: rankmodel.RankItem{ID: "b", Score: 200, ScoreTime: 1.0, Timestamp: 1}}

	if a.Less(b) {
		t.Errorf("expected a (score 100) NOT to be less than b (score 200)")
	}
	if !b.Less(a) {
		t.Errorf("expected b (score 200) to be less than a (score 100)")
	}
}

func TestItemLessEarlierScoreTimeWins(t *testing.T) {
	a := &Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1.0, Timestamp: 1}}
	b := &Item{RankItem: rankmodel.RankItem{ID: "b", Score: 100, ScoreTime: 2.0, Timestamp: 1}}

	if !a.Less(b) {
		t.Errorf("expected a (scoreTime 1.0) to be less than b (scoreTime 2.0)")
	}
	if b.Less(a) {
		t.Errorf("expected b (scoreTime 2.0) NOT to be less than a (scoreTime 1.0)")
	}
}

func TestItemLessEarlierTimestampWins(t *testing.T) {
	a := &Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1.0, Timestamp: 1}}
	b := &Item{RankItem: rankmodel.RankItem{ID: "b", Score: 100, ScoreTime: 1.0, Timestamp: 2}}

	if !a.Less(b) {
		t.Errorf("expected a (timestamp 1) to be less than b (timestamp 2)")
	}
	if b.Less(a) {
		t.Errorf("expected b (timestamp 2) NOT to be less than a (timestamp 1)")
	}
}

func TestItemLessEqual(t *testing.T) {
	a := &Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1.0, Timestamp: 1}}
	b := &Item{RankItem: rankmodel.RankItem{ID: "b", Score: 100, ScoreTime: 1.0, Timestamp: 1}}

	if a.Less(b) {
		t.Errorf("expected a NOT to be less than b when equal")
	}
	if b.Less(a) {
		t.Errorf("expected b NOT to be less than a when equal")
	}
}

func TestItemLessNonItem(t *testing.T) {
	a := &Item{RankItem: rankmodel.RankItem{ID: "a", Score: 100, ScoreTime: 1.0, Timestamp: 1}}

	if a.Less("not an item") {
		t.Errorf("expected Less to return false for non-*Item value")
	}
	if a.Less(rankmodel.RankItem{ID: "b", Score: 200}) {
		t.Errorf("expected Less to return false for value type RankItem")
	}
}

func TestItemGetID(t *testing.T) {
	item := &Item{RankItem: rankmodel.RankItem{ID: "item-1", Score: 50}}
	if item.GetID() != "item-1" {
		t.Errorf("expected GetID to return 'item-1', got %q", item.GetID())
	}
}
