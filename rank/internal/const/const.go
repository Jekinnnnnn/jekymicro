package rankconst

const (
	QueryTypeInitPeriod = iota + 1
	QueryTypeSavePeriod
	QueryTypeRankList
	QueryTypeGetMyRank
	QueryTypeStatus
	QueryTypeAddScore
	QueryTypeSetScore
	QueryTypeSetScoreWhenHigher
	QueryTypeSetScoreWhenHigherWithTime
	QueryTypeBatchQuery
)

const (
	StatusClosed = iota + 1
	StatusOpening
	StatusShowing
)
