package rankmodel

import "errors"

// RankItem represents a single entry on a leaderboard.
// Score is the primary ranking value (higher is better).
// ScoreTime is a tie-breaker in seconds; an earlier (smaller) value wins.
// Timestamp is the last update time as Unix seconds.
type RankItem struct {
	ID        string
	Score     uint64
	ScoreTime float64 // tie-break time in seconds; lower wins
	Timestamp int64   // last update time, Unix seconds
}

// DBSaveRank is the persisted snapshot of a rank for one period.
type DBSaveRank struct {
	Period   int        // period index, >= 0
	LastList []RankItem // previous period list
	List     []RankItem // current period list
}

// Validate checks that the persisted snapshot is well-formed.
func (d DBSaveRank) Validate() error {
	if d.Period < 0 {
		return errors.New("DBSaveRank.Period must be >= 0")
	}
	return nil
}

type RankListReq struct {
	RankID       string
	RankConfigID string
	From         int32
	To           int32
	Period       int32 // -1 = previous, 0 = current
}

// Validate checks that the rank list request is well-formed.
func (r RankListReq) Validate() error {
	if r.RankID == "" {
		return errors.New("RankListReq.RankID is required")
	}
	if r.RankConfigID == "" {
		return errors.New("RankListReq.RankConfigID is required")
	}
	if r.From < 1 {
		return errors.New("RankListReq.From must be >= 1")
	}
	if r.To < r.From {
		return errors.New("RankListReq.To must be >= From")
	}
	return nil
}

type RankListResp struct {
	Status   uint32
	Period   uint32
	LeftTime int64
	Items    []RankItem
}

type GetMyRankReq struct {
	RankID       string
	RankConfigID string
	ID           string
}

// Validate checks that the get-my-rank request is well-formed.
func (r GetMyRankReq) Validate() error {
	if r.RankID == "" {
		return errors.New("GetMyRankReq.RankID is required")
	}
	if r.RankConfigID == "" {
		return errors.New("GetMyRankReq.RankConfigID is required")
	}
	if r.ID == "" {
		return errors.New("GetMyRankReq.ID is required")
	}
	return nil
}

type GetMyRankResp struct {
	Rank  uint32
	Score uint64
}

type ScoreReq struct {
	RankID       string
	RankConfigID string
	ID           string
	Score        uint64
	ScoreTime    float64 // tie-break time in seconds; lower wins
}

// Validate checks that the score request is well-formed.
func (r ScoreReq) Validate() error {
	if r.RankID == "" {
		return errors.New("ScoreReq.RankID is required")
	}
	if r.RankConfigID == "" {
		return errors.New("ScoreReq.RankConfigID is required")
	}
	if r.ID == "" {
		return errors.New("ScoreReq.ID is required")
	}
	return nil
}

type ScoreResp struct {
	Rank  uint32
	Score uint64
}

// StatusReq requests the current status of a rank.
type StatusReq struct {
	RankID       string
	RankConfigID string
}

// Validate checks that the status request is well-formed.
func (r StatusReq) Validate() error {
	if r.RankID == "" {
		return errors.New("StatusReq.RankID is required")
	}
	if r.RankConfigID == "" {
		return errors.New("StatusReq.RankConfigID is required")
	}
	return nil
}

type StatusResp struct {
	Status   uint32
	Period   uint32
	LeftTime int64
}
