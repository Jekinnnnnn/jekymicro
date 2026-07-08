package base

import (
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	sortedset "github.com/jekymicro/jekymicro/submodule/pkg/sortedset"
)

// Item wraps RankItem to satisfy sortedset.ISortElement.
type Item struct {
	rankmodel.RankItem
}

var _ sortedset.ISortElement = (*Item)(nil)

// GetID returns the item's unique identifier.
func (i *Item) GetID() string { return i.ID }

// Less returns true if i should rank BEFORE other.
// Order: higher score first, then earlier ScoreTime, then earlier Timestamp.
func (i *Item) Less(other interface{}) bool {
	o, ok := other.(*Item)
	if !ok {
		return false
	}
	if i.Score != o.Score {
		return i.Score > o.Score
	}
	if i.ScoreTime != o.ScoreTime {
		return i.ScoreTime < o.ScoreTime
	}
	return i.Timestamp < o.Timestamp
}
