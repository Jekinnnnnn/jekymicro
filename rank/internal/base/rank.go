package base

import (
	"errors"
	"runtime/debug"
	"sync"
	"sync/atomic"
	"time"

	sortedset "github.com/jekymicro/jekymicro/submodule/pkg/sortedset"

	rankconst "github.com/jekymicro/jekymicro/rank/internal/rankconst"
	rankmodel "github.com/jekymicro/jekymicro/rank/internal/model"
	rankdata "github.com/jekymicro/jekymicro/rank/data"

	"github.com/jekymicro/jekymicro/pool"
	"go.uber.org/zap"
)

const (
	defaultTimerTick         = 1 * time.Second
	defaultSaveIntervalTicks = 60
	defaultExpireDuration    = 15 * 24 * time.Hour
	defaultRankChannelBuffer = 32
)

// ErrRankExpired is returned when a rank cannot be started because it is
// outside its configured active time range.
var ErrRankExpired = errors.New("rank: rank has expired")

// Message is a generic message dispatched to the rank mainLoop.
type Message struct {
	Type     string
	Args     interface{}
	Response chan interface{}
}

// LogicRank holds the runtime state for a single rank instance.
type LogicRank struct {
	rankID       string
	rankConfigID string
	period       atomic.Int32
	status       atomic.Uint32
	saveTick     atomic.Int32

	rankList     *sortedset.SortedSet
	lastRankList *sortedset.SortedSet

	rankCh  chan Message
	closeCh chan struct{}

	closeOnce sync.Once
	wg        sync.WaitGroup

	handlers map[string]Handler

	extension IExtension

	saveCallback func(rankmodel.DBSaveRank) error
}

// NewLogicRank creates a new LogicRank with the given parameters.
func NewLogicRank(rankID, rankConfigID string, period int, ext IExtension) *LogicRank {
	if ext == nil {
		ext = DefaultExtension{}
	}
	rank := &LogicRank{
		rankID:       rankID,
		rankConfigID: rankConfigID,
		rankList:     sortedset.New(),
		lastRankList: sortedset.New(),
		rankCh:       make(chan Message, defaultRankChannelBuffer),
		closeCh:      make(chan struct{}),
		handlers:     newMessageHandlers(),
		extension:    ext,
	}
	rank.period.Store(int32(period))
	rank.status.Store(rankconst.StatusOpening)
	rank.saveTick.Store(defaultSaveIntervalTicks)
	return rank
}

// SetSaveCallback sets the callback used to persist rank snapshots.
func (r *LogicRank) SetSaveCallback(cb func(rankmodel.DBSaveRank) error) {
	r.saveCallback = cb
}

// GetRankID returns the rank ID.
func (r *LogicRank) GetRankID() string { return r.rankID }

// GetRankConfigID returns the rank config ID.
func (r *LogicRank) GetRankConfigID() string { return r.rankConfigID }

// GetRankList returns a snapshot of the current rank list.
func (r *LogicRank) GetRankList() []rankmodel.RankItem {
	return copyRankItems(r.rankList)
}

// GetLastRankList returns a snapshot of the last period rank list.
func (r *LogicRank) GetLastRankList() []rankmodel.RankItem {
	return copyRankItems(r.lastRankList)
}

func copyRankItems(list *sortedset.SortedSet) []rankmodel.RankItem {
	if list == nil {
		return nil
	}
	items := make([]rankmodel.RankItem, 0, list.Len())
	list.ForRange(1, list.Len(), func(_ int, value interface{}) {
		items = append(items, value.(*Item).RankItem)
	})
	return items
}

// GetPeriod returns the current period.
func (r *LogicRank) GetPeriod() int { return int(r.period.Load()) }

// GetStatus returns the current status.
func (r *LogicRank) GetStatus() uint32 { return r.status.Load() }

// GetSaveDBRank builds a DBSaveRank snapshot from the current sortedsets.
func GetSaveDBRank(rank *LogicRank) rankmodel.DBSaveRank {
	save := rankmodel.DBSaveRank{Period: int(rank.period.Load())}

	listLen := rank.rankList.Len()
	lastListLen := rank.lastRankList.Len()
	// One allocation backs both slices; capacity-limited slices prevent overlap.
	backing := make([]rankmodel.RankItem, 0, listLen+lastListLen)
	list := backing[:0:listLen]
	lastList := backing[listLen:listLen : listLen+lastListLen]

	rank.rankList.ForRange(1, listLen, func(_ int, value interface{}) {
		item := value.(*Item)
		list = append(list, item.RankItem)
	})
	save.List = list

	rank.lastRankList.ForRange(1, lastListLen, func(_ int, value interface{}) {
		item := value.(*Item)
		lastList = append(lastList, item.RankItem)
	})
	save.LastList = lastList

	return save
}

// saveRank persists the rank state via the saveCallback if set.
func saveRank(rank *LogicRank) {
	dbRank := GetSaveDBRank(rank)
	zap.L().Debug("saveRank: persisting rank",
		zap.String("rankID", rank.rankID),
		zap.Int("period", dbRank.Period),
		zap.Int("listLen", len(dbRank.List)),
		zap.Int("lastListLen", len(dbRank.LastList)),
	)
	if rank.saveCallback != nil {
		if err := rank.saveCallback(dbRank); err != nil {
			zap.L().Error("saveRank: callback failed",
				zap.String("rankID", rank.rankID),
				zap.Error(err),
			)
		}
	}
}

// initRank initializes the rank in the backing store.
func initRank(rank *LogicRank) error {
	dbRank := GetSaveDBRank(rank)
	zap.L().Info("initRank",
		zap.String("rankID", rank.rankID),
		zap.String("rankConfigID", rank.rankConfigID),
		zap.Int("period", dbRank.Period),
	)
	// TODO(Task 8): replace with actual init store call
	return nil
}

// beforeStop performs cleanup before the rank stops.
func beforeStop(rank *LogicRank) {
	saveRank(rank)
	rank.closeOnce.Do(func() {
		close(rank.closeCh)
	})
	rank.rankList.Release()
	rank.lastRankList.Release()
}

// Wait blocks until the rank's mainLoop has exited.
func (r *LogicRank) Wait() {
	r.wg.Wait()
}

// mainLoop is the core event loop for a LogicRank.
func mainLoop(rank *LogicRank) {
	rank.wg.Add(1)
	defer rank.wg.Done()

	ticker := time.NewTicker(defaultTimerTick)
	defer func() {
		if err := recover(); err != nil {
			zap.L().Error("rank mainLoop panic",
				zap.String("rankID", rank.rankID),
				zap.Any("err", err),
				zap.String("stack", string(debug.Stack())),
			)
			beforeStop(rank)
			// TODO: notify dispatch layer to remove this rankID from the map.
		}
		ticker.Stop()
	}()

	for {
		select {
		case <-ticker.C:
			onTick(rank)
		case msg := <-rank.rankCh:
			zap.L().Debug("rank message received",
				zap.String("rankID", rank.rankID),
				zap.String("type", msg.Type),
			)
			var response interface{}
			if handler, ok := rank.handlers[msg.Type]; ok {
				var err error
				response, err = handler(rank, msg.Args)
				if err != nil {
					zap.L().Error("rank message handler error",
						zap.String("rankID", rank.rankID),
						zap.String("type", msg.Type),
						zap.Error(err),
					)
				}
			} else {
				zap.L().Warn("rank message handler not found",
					zap.String("rankID", rank.rankID),
					zap.String("type", msg.Type),
				)
			}
			if msg.Response != nil {
				select {
				case msg.Response <- response:
				default:
					zap.L().Warn("rank response dropped",
						zap.String("rankID", rank.rankID),
						zap.String("type", msg.Type))
				}
			}
		case _, ok := <-rank.closeCh:
			if !ok {
				return
			}
		}
	}
}

// onTick handles the per-tick logic.
func onTick(rank *LogicRank) {
	if isRunning(rank) {
		rank.saveTick.Add(-1)
		if rank.saveTick.Load() == 0 {
			saveRank(rank)
			rank.saveTick.Store(defaultSaveIntervalTicks)
		}
	}
	_ = rank.extension.OnTick(rank, false)
}

// isRunning reports whether the rank is currently open.
func isRunning(rank *LogicRank) bool {
	return rank.status.Load() == rankconst.StatusOpening
}

// isShowing reports whether the rank is in showing (pre-start) state.
func isShowing(rank *LogicRank) bool {
	return rank.status.Load() == rankconst.StatusShowing
}

// InitRank creates and initializes a new rank, then starts its mainLoop.
func InitRank(rankID, rankConfigID string, ext IExtension, saveCB func(rankmodel.DBSaveRank) error) (chan Message, error) {
	now := time.Now()
	newPeriod, startTime, _, err := rankdata.GetRankPeriodTimeRangeWithNow(rankConfigID, now)
	if err != nil {
		return nil, err
	}

	rank := NewLogicRank(rankID, rankConfigID, newPeriod, ext)
	if now.Before(startTime) {
		rank.status.Store(rankconst.StatusShowing)
	} else {
		rank.status.Store(rankconst.StatusOpening)
	}

	if saveCB != nil {
		rank.SetSaveCallback(saveCB)
	}

	if err := initRank(rank); err != nil {
		return nil, err
	}
	if err := pool.Submit(func() {
		mainLoop(rank)
	}); err != nil {
		return nil, err
	}

	zap.L().Info("LogicRank InitRank ok",
		zap.String("rankID", rank.rankID),
		zap.String("rankConfigID", rank.rankConfigID),
		zap.Int("period", int(rank.period.Load())),
	)
	return rank.rankCh, nil
}

// Start restores a rank from persisted state and starts its mainLoop.
func Start(rankID, rankConfigID string, ext IExtension, dbRank rankmodel.DBSaveRank, saveCB func(rankmodel.DBSaveRank) error) (chan Message, error) {
	rank := NewLogicRank(rankID, rankConfigID, dbRank.Period, ext)
	for _, ri := range dbRank.List {
		rank.rankList.Insert(&Item{RankItem: ri})
	}
	for _, ri := range dbRank.LastList {
		rank.lastRankList.Insert(&Item{RankItem: ri})
	}

	if saveCB != nil {
		rank.SetSaveCallback(saveCB)
	}

	expired := rank.extension.OnTick(rank, true)
	zap.L().Info("LogicRank Start",
		zap.String("rankID", rank.rankID),
		zap.String("rankConfigID", rank.rankConfigID),
		zap.Bool("expired", expired),
	)
	if expired {
		return nil, ErrRankExpired
	}

	if err := pool.Submit(func() {
		mainLoop(rank)
	}); err != nil {
		return nil, err
	}
	return rank.rankCh, nil
}

// GoNextRound advances the rank to the next period.
func GoNextRound(rank *LogicRank, inStart bool, now time.Time) bool {
	newPeriod, startTime, _, err := rankdata.GetRankPeriodTimeRangeWithNow(rank.rankConfigID, now)
	if err != nil {
		beforeStop(rank)
		expireTime := defaultExpireDuration
		if rank.extension != nil {
			expireTime = rank.extension.GetRankExpireTime()
		}
		// TODO(Task 8): set expired time in store
		_ = expireTime
		if !inStart {
			// TODO(Task 8): disconnect from dispatch
		}
		rank.status.Store(rankconst.StatusClosed)
		zap.L().Info("rank.GoNextRound no next period, rank is CLOSED",
			zap.String("rankID", rank.rankID),
			zap.Bool("inStart", inStart),
		)
		return false
	}

	oldLast := rank.lastRankList
	oldCurrent := rank.rankList
	if rank.period.Load() == int32(newPeriod-1) {
		rank.lastRankList = oldCurrent
	} else {
		rank.lastRankList = sortedset.New()
		oldCurrent.Release()
	}
	oldLast.Release()
	rank.rankList = sortedset.New()

	if rank.extension != nil {
		if hook, ok := rank.extension.(OnAfterGoNextRoundHook); ok {
			hook.OnAfterGoNextRound(rank.rankID, rank.rankConfigID, rank.rankList)
		}
	}

	saveRank(rank)
	zap.L().Info("rank.GoNextRound",
		zap.String("rankID", rank.rankID),
		zap.Int("lastPeriod", int(rank.period.Load())),
		zap.Int("nextPeriod", newPeriod),
	)

	rank.period.Store(int32(newPeriod))
	if now.Before(startTime) {
		rank.status.Store(rankconst.StatusShowing)
		rank.saveTick.Store(int32(startTime.Sub(now) / defaultTimerTick))
	} else {
		rank.saveTick.Store(defaultSaveIntervalTicks)
		rank.status.Store(rankconst.StatusOpening)
	}
	return true
}

// CheckNewRound checks whether the rank should advance to a new round.
func CheckNewRound(rank *LogicRank, inStart bool) (expire bool, settleLog map[string]struct{}) {
	now := time.Now().Local()
	_, err := rankdata.GetRankConfig(rank.rankConfigID)
	if err != nil {
		zap.L().Error("rank.CheckNewRound config not found",
			zap.String("rankID", rank.rankID),
			zap.String("rankConfigID", rank.rankConfigID),
		)
		return
	}
	startTime, stopTime, err := rankdata.GetRankPeriodTimeRange(rank.rankConfigID, int(rank.period.Load()), now)
	if err != nil {
		zap.L().Error("rank.CheckNewRound GetRankPeriodTimeRange err",
			zap.String("rankID", rank.rankID),
			zap.Error(err),
		)
		return
	}

	goSettle := false
	expired, err := rankdata.IsRankExpired(rank.rankConfigID, now)
	if err != nil {
		zap.L().Error("rank.CheckNewRound IsRankExpired err",
			zap.String("rankID", rank.rankID),
			zap.Error(err),
		)
		return
	}
	if expired {
		goSettle = true
	}

	if !goSettle {
		if now.Before(startTime) {
			if isShowing(rank) {
				return
			}
			expire = !GoNextRound(rank, inStart, now)
			return
		} else if now.Before(stopTime) {
			rank.status.Store(rankconst.StatusOpening)
			return
		}
		expire = !GoNextRound(rank, inStart, now)
		return
	}

	// settle logic placeholder (reward settlement will be handled in a later task)
	expire = !GoNextRound(rank, inStart, now)
	return
}

// calcRoundPeriodLeftTime calculates the remaining seconds in the current period.
func calcRoundPeriodLeftTime(rankConfigID string, period int, now time.Time) int64 {
	_, periodStopTime, err := rankdata.GetRankPeriodTimeRange(rankConfigID, period, now)
	if err != nil {
		return -1
	}
	return int64(periodStopTime.Sub(now).Seconds())
}

// checkRankCnt trims the rank list to the configured save count.
func checkRankCnt(rank *LogicRank) {
	rankCnt, err := rankdata.GetRankSaveCnt(rank.rankConfigID)
	if err != nil {
		return
	}
	curRankCnt := uint32(rank.rankList.Len())
	if rankCnt >= curRankCnt {
		return
	}
	rank.rankList.RemoveLastN(int(curRankCnt-rankCnt), nil)
}
