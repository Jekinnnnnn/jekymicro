package base

import (
	"errors"
	"fmt"
	"time"

	rankconst "github.com/jekymicro/jekymicro/rank/internal/rankconst"
	rankcodec "github.com/jekymicro/jekymicro/rank/internal/codec"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	rankdata "github.com/jekymicro/jekymicro/rank/data"
)

// ErrUnsupportedRequest is returned when a handler receives an unexpected request type.
var ErrUnsupportedRequest = errors.New("rank: unsupported request type")

// Handler is a function that handles a rank message.
type Handler func(*LogicRank, interface{}) (interface{}, error)

// newMessageHandlers returns the registry of message handlers.
func newMessageHandlers() map[string]Handler {
	return map[string]Handler{
		rankconst.MsgTypeRankList:                  handleRankList,
		rankconst.MsgTypeGetMyRank:                 handleGetMyRank,
		rankconst.MsgTypeStatus:                    handleStatus,
		rankconst.MsgTypeAddScore:                  handleAddScore,
		rankconst.MsgTypeSetScore:                  handleSetScore,
		rankconst.MsgTypeSetScoreWhenHigher:        handleSetScoreWhenHigher,
		rankconst.MsgTypeSetScoreWhenHigherWithTime: handleSetScoreWithTimeWhenHigher,
		rankconst.MsgTypeBatchQuery:                handleBatchQuery,
		rankconst.MsgTypeStop:                      handleStop,
	}
}

func handleRankList(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	if !isRunning(rank) {
		return nil, fmt.Errorf("rank %s is not running", rank.rankID)
	}
	req, ok := iArgs.(rankmodel.RankListReq)
	if !ok {
		return nil, fmt.Errorf("%w: got %T", ErrUnsupportedRequest, iArgs)
	}
	if req.From < 1 || req.To < req.From {
		return rankmodel.RankListResp{Status: rank.status.Load()}, nil
	}
	showCnt, err := rankdata.GetRankShowCnt(rank.rankConfigID)
	if err != nil {
		return nil, err
	}
	if req.To > int32(showCnt) {
		req.To = int32(showCnt)
	}
	if req.From > req.To {
		return rankmodel.RankListResp{Status: rank.status.Load()}, nil
	}
	resp := rankmodel.RankListResp{
		Status: rank.status.Load(),
	}
	items := make([]rankmodel.RankItem, 0)
	loopFunc := func(valueRank int, value interface{}) {
		item := value.(*Item)
		items = append(items, rankmodel.RankItem{
			ID:        item.ID,
			Score:     item.Score,
			ScoreTime: item.ScoreTime,
			Timestamp: item.Timestamp,
		})
	}
	if req.Period == -1 {
		resp.Status = rankconst.StatusShowing
		rank.lastRankList.ForRange(int(req.From), int(req.To-req.From+1), loopFunc)
		resp.Period = uint32(rank.period.Load())
		resp.LeftTime = 0
	} else {
		rank.rankList.ForRange(int(req.From), int(req.To-req.From+1), loopFunc)
		resp.Period = uint32(rank.period.Load()) + 1
		resp.LeftTime = calcRoundPeriodLeftTime(rank.rankConfigID, int(rank.period.Load()), time.Now())
	}
	resp.Items = items
	return resp, nil
}

func handleGetMyRank(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	if !isRunning(rank) {
		return nil, nil
	}
	req, ok := iArgs.(rankmodel.GetMyRankReq)
	if !ok {
		return nil, fmt.Errorf("%w: got %T", ErrUnsupportedRequest, iArgs)
	}
	value, ok := rank.rankList.Get(req.ID)
	resp := rankmodel.GetMyRankResp{}
	if ok {
		item := value.(*Item)
		resp.Score = item.Score
		resp.Rank = uint32(rank.rankList.GetRankByValue(item))
	}
	return resp, nil
}

func handleStatus(rank *LogicRank, _ interface{}) (interface{}, error) {
	resp := rankmodel.StatusResp{}
	if !isRunning(rank) {
		resp.Status = rankconst.StatusClosed
		return resp, nil
	}
	resp.Status = rank.status.Load()
	resp.LeftTime = calcRoundPeriodLeftTime(rank.rankConfigID, int(rank.period.Load()), time.Now())
	resp.Period = uint32(rank.period.Load()) + 1
	return resp, nil
}

func handleAddScore(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	now := time.Now().Unix()
	if !isRunning(rank) {
		return nil, nil
	}
	req, ok := iArgs.(rankmodel.ScoreReq)
	if !ok {
		return nil, fmt.Errorf("%w: got %T", ErrUnsupportedRequest, iArgs)
	}
	resp := rankmodel.ScoreResp{}
	value, ok := rank.rankList.Get(req.ID)
	var item *Item
	if ok {
		item = value.(*Item)
		item.Score = item.Score + req.Score
	} else {
		lowest, err := rankdata.GetRankLowestScore(rank.rankConfigID)
		if err != nil {
			return nil, fmt.Errorf("rank config missing for %s: %w", rank.rankConfigID, err)
		}
		if lowest > uint32(req.Score) {
			return nil, nil
		}
		item = &Item{rankmodel.RankItem{ID: req.ID, Score: req.Score}}
	}
	item.Timestamp = now
	insertRank := rank.rankList.Insert(item)
	resp.Rank = uint32(insertRank)
	resp.Score = item.Score
	checkRankCnt(rank)
	return resp, nil
}

func handleSetScore(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	now := time.Now().Unix()
	if !isRunning(rank) {
		return nil, nil
	}
	req, ok := iArgs.(rankmodel.ScoreReq)
	if !ok {
		return nil, fmt.Errorf("%w: got %T", ErrUnsupportedRequest, iArgs)
	}
	lowest, err := rankdata.GetRankLowestScore(rank.rankConfigID)
	if err != nil {
		return nil, fmt.Errorf("rank config missing for %s: %w", rank.rankConfigID, err)
	}
	if lowest > uint32(req.Score) {
		return nil, nil
	}
	item := &Item{rankmodel.RankItem{ID: req.ID, Score: req.Score}}
	item.Timestamp = now
	insertRank := rank.rankList.Insert(item)
	resp := rankmodel.ScoreResp{
		Rank:  uint32(insertRank),
		Score: req.Score,
	}
	checkRankCnt(rank)
	return resp, nil
}

func handleSetScoreWhenHigher(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	now := time.Now().Unix()
	if !isRunning(rank) {
		return nil, nil
	}
	req, ok := iArgs.(rankmodel.ScoreReq)
	if !ok {
		return nil, fmt.Errorf("%w: got %T", ErrUnsupportedRequest, iArgs)
	}
	lowest, err := rankdata.GetRankLowestScore(rank.rankConfigID)
	if err != nil {
		return nil, fmt.Errorf("rank config missing for %s: %w", rank.rankConfigID, err)
	}
	if lowest > uint32(req.Score) {
		return nil, nil
	}
	value, ok := rank.rankList.Get(req.ID)
	var item *Item
	resp := rankmodel.ScoreResp{}
	if ok {
		item = value.(*Item)
		if item.Score < req.Score {
			item.Score = req.Score
			item.Timestamp = now
			insertRank := rank.rankList.Insert(item)
			resp.Rank = uint32(insertRank)
			resp.Score = req.Score
		} else {
			resp.Rank = uint32(rank.rankList.GetRankByID(item.ID))
			resp.Score = item.Score
		}
	} else {
		item = &Item{rankmodel.RankItem{ID: req.ID, Score: req.Score}}
		item.Timestamp = now
		insertRank := rank.rankList.Insert(item)
		resp.Rank = uint32(insertRank)
		resp.Score = req.Score
	}
	checkRankCnt(rank)
	return resp, nil
}

func handleSetScoreWithTimeWhenHigher(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	now := time.Now().Unix()
	if !isRunning(rank) {
		return nil, nil
	}
	req, ok := iArgs.(rankmodel.ScoreReq)
	if !ok {
		return nil, fmt.Errorf("%w: got %T", ErrUnsupportedRequest, iArgs)
	}
	lowest, err := rankdata.GetRankLowestScore(rank.rankConfigID)
	if err != nil {
		return nil, fmt.Errorf("rank config missing for %s: %w", rank.rankConfigID, err)
	}
	if lowest > uint32(req.Score) {
		return nil, nil
	}
	value, ok := rank.rankList.Get(req.ID)
	var item *Item
	resp := rankmodel.ScoreResp{}
	if ok {
		item = value.(*Item)
		if item.Score < req.Score || (item.Score == req.Score && item.ScoreTime > req.ScoreTime) {
			item.Score = req.Score
			item.ScoreTime = req.ScoreTime
			item.Timestamp = now
			insertRank := rank.rankList.Insert(item)
			resp.Rank = uint32(insertRank)
			resp.Score = req.Score
		} else {
			resp.Rank = uint32(rank.rankList.GetRankByID(item.ID))
			resp.Score = item.Score
		}
	} else {
		item = &Item{rankmodel.RankItem{ID: req.ID, Score: req.Score, ScoreTime: req.ScoreTime}}
		item.Timestamp = now
		insertRank := rank.rankList.Insert(item)
		resp.Rank = uint32(insertRank)
		resp.Score = req.Score
	}
	checkRankCnt(rank)
	return resp, nil
}

func handleBatchQuery(rank *LogicRank, iArgs interface{}) (interface{}, error) {
	queries, ok := iArgs.([]Message)
	if !ok {
		return nil, fmt.Errorf("batch query expects []Message, got %T", iArgs)
	}
	batchResponse := make([][]byte, len(queries))
	var errs []error
	for i, query := range queries {
		var byteResponse []byte
		if handler, ok := rank.handlers[query.Type]; ok {
			queryResponse, err := handler(rank, query.Args)
			if err != nil {
				errs = append(errs, fmt.Errorf("sub-request %d (%s): %w", i, query.Type, err))
			} else if queryResponse != nil {
				b, err := rankcodec.Marshal(queryResponse)
				if err != nil {
					errs = append(errs, fmt.Errorf("sub-request %d (%s) marshal: %w", i, query.Type, err))
				} else {
					byteResponse = b
				}
			}
		} else {
			errs = append(errs, fmt.Errorf("sub-request %d: unknown message type %s", i, query.Type))
		}
		batchResponse[i] = byteResponse
	}
	if len(errs) > 0 {
		return batchResponse, fmt.Errorf("batch query failed with %d error(s): %v", len(errs), errs)
	}
	return batchResponse, nil
}

func handleStop(rank *LogicRank, _ interface{}) (interface{}, error) {
	beforeStop(rank)
	return nil, nil
}
