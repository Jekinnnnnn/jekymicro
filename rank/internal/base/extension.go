package base

import (
	"time"

	sortedset "github.com/jekymicro/jekymicro/submodule/pkg/sortedset"
)

// IExtension defines optional hooks for a LogicRank instance.
type IExtension interface {
	GetRankExpireTime() time.Duration
	OnTick(rank *LogicRank, inStart bool) bool
}

// DefaultExtension provides a default no-op extension that only checks for new rounds.
type DefaultExtension struct{}

func (DefaultExtension) GetRankExpireTime() time.Duration { return 7 * 24 * time.Hour }
func (DefaultExtension) OnTick(rank *LogicRank, inStart bool) bool {
	expired, _ := CheckNewRound(rank, inStart)
	return expired
}

// OnAfterGoNextRoundHook is an optional hook invoked after a rank advances to the next period.
type OnAfterGoNextRoundHook interface {
	OnAfterGoNextRound(rankID string, rankConfigID string, rankList *sortedset.SortedSet)
}
