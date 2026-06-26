package rankmodel

type RankItem struct {
	ID        string
	Score     uint64
	ScoreTime float64
	Timestamp int64
}

type DBSaveRank struct {
	Period   int
	LastList []RankItem
	List     []RankItem
}

type RankListReq struct {
	RankID       string
	RankConfigID string
	From         int32
	To           int32
	Period       int32 // -1 = previous, 0 = current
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

type GetMyRankResp struct {
	Rank  uint32
	Score uint64
}

type ScoreReq struct {
	RankID       string
	RankConfigID string
	ID           string
	Score        uint64
	ScoreTime    float64
}

type ScoreResp struct {
	Rank  uint32
	Score uint64
}

type StatusResp struct {
	Status   uint32
	Period   uint32
	LeftTime int64
}
