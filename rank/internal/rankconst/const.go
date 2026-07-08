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
	MsgTypeRankList                  = "ranklist"
	MsgTypeGetMyRank                 = "getmyrank"
	MsgTypeStatus                    = "status"
	MsgTypeAddScore                  = "addscore"
	MsgTypeSetScore                  = "setscore"
	MsgTypeSetScoreWhenHigher        = "setscorewhenhigher"
	MsgTypeSetScoreWhenHigherWithTime = "setscorewhenhigherwithtime"
	MsgTypeBatchQuery                = "batch"
	MsgTypeStop                      = "stop"
)

const (
	StatusClosed = iota + 1
	StatusOpening
	StatusShowing
)
