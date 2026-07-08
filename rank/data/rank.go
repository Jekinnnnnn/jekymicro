package rankdata

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jekymicro/jekymicro/data"
)

var (
	ErrDataNotFound      = errors.New("rank data not found")
	ErrTimeRangeNotFound = errors.New("rank time range not found")
)

// RankConfig mirrors the original ExcelSheet but adapted for the new framework.
type RankConfig struct {
	RankCnt       uint32            `json:"rankCnt"`
	ShowCnt       uint32            `json:"showCnt"`
	Lowest        uint32            `json:"lowest"`
	Start         string            `json:"start"`
	Stop          string            `json:"stop"`
	CycleInterval int64             `json:"cycleInterval"`
	TimeType      int               `json:"timeType"`
	Args          map[string]string `json:"args"`
}

var nilConfig = RankConfig{}

// ---------------------------------------------------------------------------
// IData implementation
// ---------------------------------------------------------------------------

var cfg atomic.Pointer[RankData]

func init() {
	rd := NewRankData()
	cfg.Store(rd)
	data.GetDataManager().Add("rank.json", rd)
}

// NewRankData creates a fresh RankData instance with empty source/backup maps.
func NewRankData() *RankData {
	return &RankData{
		source: map[string]RankConfig{},
		backup: map[string]RankConfig{},
	}
}

// SetRankData replaces the global RankData instance. Intended for tests.
func SetRankData(rd *RankData) {
	cfg.Store(rd)
}

// GetRankData returns the current global RankData instance.
func GetRankData() *RankData {
	return cfg.Load()
}

// RankData implements data.IData for rank.json hot-reload.
type RankData struct {
	source map[string]RankConfig
	backup map[string]RankConfig
	mu     sync.RWMutex

	validByteData []byte
}

// Validate checks that the JSON payload is well-formed and contains required fields.
func (d *RankData) Validate(raw []byte) ([]byte, error) {
	_, normalized, err := validateRankData(raw)
	if err != nil {
		return nil, err
	}
	d.mu.Lock()
	d.validByteData = normalized
	d.mu.Unlock()
	return normalized, nil
}

// Apply unmarshals the (already validated) payload into the active source map.
// The caller is responsible for passing data that has already passed Validate.
func (d *RankData) Apply(raw []byte) error {
	var template map[string]RankConfig
	if err := json.Unmarshal(raw, &template); err != nil {
		return err
	}
	d.mu.Lock()
	d.backup = d.source
	d.source = template
	d.mu.Unlock()
	return nil
}

// validateRankData parses and validates raw JSON without mutating RankData state.
func validateRankData(raw []byte) (map[string]RankConfig, []byte, error) {
	var template map[string]RankConfig
	if err := json.Unmarshal(raw, &template); err != nil {
		return nil, nil, err
	}
	if len(template) == 0 {
		return nil, nil, errors.New("rank checkData: no RankConfig entries")
	}

	for id, info := range template {
		if info.RankCnt == nilConfig.RankCnt {
			return nil, nil, fmt.Errorf("rankCheckData.id=%s miss rank cnt", id)
		}
		if info.ShowCnt == nilConfig.ShowCnt {
			return nil, nil, fmt.Errorf("rankCheckData.id=%s miss show cnt", id)
		}
		if info.Lowest == nilConfig.Lowest {
			return nil, nil, fmt.Errorf("rankCheckData.id=%s miss lowest score", id)
		}
		if info.Start == nilConfig.Start {
			return nil, nil, fmt.Errorf("rankCheckData.id=%s miss start time config", id)
		}
		if info.Stop == nilConfig.Stop {
			return nil, nil, fmt.Errorf("rankCheckData.id=%s miss stop time config", id)
		}
	}

	normalized, err := json.Marshal(template)
	if err != nil {
		return nil, nil, err
	}
	return template, normalized, nil
}

// Rollback restores the last backup.
func (d *RankData) Rollback() {
	d.mu.Lock()
	d.source = d.backup
	d.mu.Unlock()
}

// GetValidByteData returns the last validated bytes (or nil).
func (d *RankData) GetValidByteData() []byte {
	d.mu.RLock()
	defer d.mu.RUnlock()
	return d.validByteData
}

func getSheet() map[string]RankConfig {
	rd := cfg.Load()
	rd.mu.RLock()
	defer rd.mu.RUnlock()
	return rd.source
}

// NewData returns the global RankData instance as data.IData.
func NewData() data.IData {
	return cfg.Load()
}

// GetRankConfig returns the configuration for a given rank ID.
func GetRankConfig(rankID string) (RankConfig, error) {
	table := getSheet()
	rankConfig, ok := table[rankID]
	if !ok {
		return nilConfig, ErrDataNotFound
	}
	return rankConfig, nil
}

// GetRankSaveCnt returns the RankCnt (save count) for a given rank ID.
func GetRankSaveCnt(rankID string) (uint32, error) {
	rankConfig, err := GetRankConfig(rankID)
	if err != nil {
		return nilConfig.RankCnt, err
	}
	return rankConfig.RankCnt, nil
}

// GetRankLowestScore returns the Lowest score threshold for a given rank ID.
func GetRankLowestScore(rankID string) (uint32, error) {
	rankConfig, err := GetRankConfig(rankID)
	if err != nil {
		return nilConfig.Lowest, err
	}
	return rankConfig.Lowest, nil
}

// GetRankShowCnt returns the ShowCnt for a given rank ID.
func GetRankShowCnt(rankID string) (uint32, error) {
	rankConfig, err := GetRankConfig(rankID)
	if err != nil {
		return nilConfig.ShowCnt, err
	}
	return rankConfig.ShowCnt, nil
}

// ---------------------------------------------------------------------------
// Time-type registry (extensible)
// ---------------------------------------------------------------------------

// IRankTimeConfig defines the interface for time-period handlers.
type IRankTimeConfig interface {
	ConvertStringTimeToDateTime(strTime string, now time.Time) (time.Time, error)
	GetPeriodTimeRangeWithNow(startStrTime, stopStrTime string, interval int64, now time.Time, args map[string]string) (int, time.Time, time.Time, error)
	GetPeriodTimeRange(period int, startStrTime, stopStrTime string, interval int64, now time.Time, args map[string]string) (time.Time, time.Time, error)
}

const (
	TimeTypePeriod = iota
	TimeTypeDaily
	TimeTypeWeekly
)

var rankTimeConfigHandlers = map[int]IRankTimeConfig{
	TimeTypePeriod: Period{},
	TimeTypeDaily:  Daily{},
	TimeTypeWeekly: Weekly{},
}

// RegisterTimeTypeHandler registers a custom time-type handler. Safe for init()-time use.
func RegisterTimeTypeHandler(timeType int, handler IRankTimeConfig) {
	rankTimeConfigHandlers[timeType] = handler
}

// ---------------------------------------------------------------------------
// Time helpers
// ---------------------------------------------------------------------------

// GetRankPeriodTimeRangeWithNow returns the current period index and its [start, stop)
// for the given rank ID evaluated at "now".
func GetRankPeriodTimeRangeWithNow(rankID string, now time.Time) (int, time.Time, time.Time, error) {
	rankConfig, err := GetRankConfig(rankID)
	if err != nil {
		return -1, time.Time{}, time.Time{}, err
	}
	timeType := rankConfig.TimeType
	if timeType == 0 {
		timeType = TimeTypeDaily
	}
	rankHandler, ok := rankTimeConfigHandlers[timeType]
	if !ok {
		return -1, time.Time{}, time.Time{}, fmt.Errorf("rankID=%s has no time handler for timeType=%d", rankID, timeType)
	}
	return rankHandler.GetPeriodTimeRangeWithNow(rankConfig.Start, rankConfig.Stop, rankConfig.CycleInterval, now, rankConfig.Args)
}

// GetRankPeriodTimeRange returns the [start, stop) for a specific period index.
func GetRankPeriodTimeRange(rankID string, period int, now time.Time) (time.Time, time.Time, error) {
	rankConfig, err := GetRankConfig(rankID)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	timeType := rankConfig.TimeType
	if timeType == 0 {
		timeType = TimeTypeDaily
	}
	rankHandler, ok := rankTimeConfigHandlers[timeType]
	if !ok {
		return time.Time{}, time.Time{}, fmt.Errorf("rankID=%s has no time handler for timeType=%d", rankID, timeType)
	}
	return rankHandler.GetPeriodTimeRange(period, rankConfig.Start, rankConfig.Stop, rankConfig.CycleInterval, now, rankConfig.Args)
}

// IsRankExpired reports whether the rank is currently outside any valid time range.
// It returns an error if the rank configuration or time range cannot be determined.
func IsRankExpired(rankID string, now time.Time) (bool, error) {
	_, _, _, err := GetRankPeriodTimeRangeWithNow(rankID, now)
	if err == nil {
		return false, nil
	}
	if errors.Is(err, ErrTimeRangeNotFound) {
		return true, nil
	}
	return false, err
}

// ---------------------------------------------------------------------------
// Built-in handlers
// ---------------------------------------------------------------------------

// Period handles fixed-interval period-based ranges.
type Period struct{}

func (Period) ConvertStringTimeToDateTime(strTime string, now time.Time) (time.Time, error) {
	return time.ParseInLocation("2006-01-02 15:04:05", strTime, now.Location())
}

func (Period) GetPeriodTimeRangeWithNow(startStrTime, stopStrTime string, interval int64, now time.Time, _ map[string]string) (int, time.Time, time.Time, error) {
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startStrTime, now.Location())
	if err != nil {
		return 0, time.Time{}, time.Time{}, err
	}
	stopTime, err := time.ParseInLocation("2006-01-02 15:04:05", stopStrTime, now.Location())
	if err != nil {
		return 0, time.Time{}, time.Time{}, err
	}
	if now.Before(startTime) || now.After(stopTime) {
		return 0, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}
	if interval == 0 {
		return 0, startTime, stopTime, nil
	}
	period := int(now.Sub(startTime).Seconds() / float64(interval*86400))
	periodStart := startTime.Add(time.Second * time.Duration(interval*86400*int64(period)))
	periodStop := periodStart.Add(time.Second * time.Duration(interval*86400-1))
	if periodStop.After(stopTime) {
		periodStop = stopTime
	}
	return period, periodStart, periodStop, nil
}

func (Period) GetPeriodTimeRange(period int, startStrTime, stopStrTime string, interval int64, now time.Time, _ map[string]string) (time.Time, time.Time, error) {
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startStrTime, now.Location())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	stopTime, err := time.ParseInLocation("2006-01-02 15:04:05", stopStrTime, now.Location())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	if interval == 0 {
		return startTime, stopTime, nil
	}
	periodStart := startTime.Add(time.Second * time.Duration(interval*86400*int64(period)))
	periodStop := periodStart.Add(time.Second * time.Duration(interval*86400-1))
	if periodStop.After(stopTime) {
		periodStop = stopTime
	}
	return periodStart, periodStop, nil
}

// Daily handles same-day (non-cross-day) daily ranges.
type Daily struct{}

func (Daily) ConvertStringTimeToDateTime(strTime string, now time.Time) (time.Time, error) {
	layout := "15:04:05"
	hmsTime, err := time.ParseInLocation(layout, strTime, now.Location())
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(now.Year(), now.Month(), now.Day(), hmsTime.Hour(), hmsTime.Minute(), hmsTime.Second(), 0, now.Location()), nil
}

func (Daily) GetPeriodTimeRangeWithNow(startStrTime, stopStrTime string, _ int64, now time.Time, args map[string]string) (int, time.Time, time.Time, error) {
	period := 0
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startStrTime, now.Location())
	if err != nil {
		return period, time.Time{}, time.Time{}, err
	}
	stopTime, err := time.ParseInLocation("2006-01-02 15:04:05", stopStrTime, now.Location())
	if err != nil {
		return period, time.Time{}, time.Time{}, err
	}
	if now.Before(startTime) || now.After(stopTime) {
		return period, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}

	period = int(now.Sub(startTime).Hours()) / 24

	dailyStartStringTime, ok := args["start"]
	if !ok {
		return period, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}
	dailyEndStringTime, ok := args["end"]
	if !ok {
		return period, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}

	dailyStartTime, err := Daily{}.ConvertStringTimeToDateTime(dailyStartStringTime, now)
	if err != nil {
		return period, time.Time{}, time.Time{}, err
	}
	dailyEndTime, err := Daily{}.ConvertStringTimeToDateTime(dailyEndStringTime, now)
	if err != nil {
		return period, time.Time{}, time.Time{}, err
	}

	if dailyStartTime.After(dailyEndTime) || dailyStartTime.Equal(dailyEndTime) {
		// Cross-day daily (e.g. 05:00:00 -> 04:59:59)
		if now.Before(dailyStartTime) {
			// Before today's daily start: belongs to previous day cycle
			period--
			if period < 0 {
				return period, time.Time{}, time.Time{}, ErrTimeRangeNotFound
			}
			dailyStartTime = dailyStartTime.AddDate(0, 0, -1)
			// dailyEndTime is already the end of the previous day's cycle (e.g. 04:59:59 today),
			// so we do NOT shift it back.
		} else if now.After(dailyEndTime) {
			// After daily end but before daily start (cross-day): current day cycle, end is next day
			dailyEndTime = dailyEndTime.AddDate(0, 0, 1)
		} else {
			// Between daily start and daily end (same day): current day cycle, end is next day
			dailyEndTime = dailyEndTime.AddDate(0, 0, 1)
		}
	} else {
		// Same-day daily (e.g. 09:00:00 -> 19:00:00)
		if now.After(dailyEndTime) {
			period++
			dailyStartTime = dailyStartTime.AddDate(0, 0, 1)
			dailyEndTime = dailyEndTime.AddDate(0, 0, 1)
		}
	}

	if dailyStartTime.After(stopTime) {
		return period, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}
	if dailyEndTime.After(stopTime) {
		dailyEndTime = stopTime
	}
	return period, dailyStartTime, dailyEndTime, nil
}

func (Daily) GetPeriodTimeRange(period int, startStrTime, _ string, _ int64, now time.Time, args map[string]string) (time.Time, time.Time, error) {
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startStrTime, now.Location())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	startTime = startTime.AddDate(0, 0, period)

	dailyStartStringTime, ok := args["start"]
	if !ok {
		return time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}
	dailyEndStringTime, ok := args["end"]
	if !ok {
		return time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}

	dailyStartTime, err := Daily{}.ConvertStringTimeToDateTime(dailyStartStringTime, startTime)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}
	dailyEndTime, err := Daily{}.ConvertStringTimeToDateTime(dailyEndStringTime, startTime)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	if dailyStartTime.After(dailyEndTime) || dailyStartTime.Equal(dailyEndTime) {
		// Cross-day daily (e.g. 05:00:00 -> 04:59:59)
		dailyEndTime = dailyEndTime.AddDate(0, 0, 1)
	}
	return dailyStartTime, dailyEndTime, nil
}

// Weekly handles natural-week ranges (Monday 00:00:00 -> next Monday 00:00:00).
type Weekly struct{}

func (Weekly) ConvertStringTimeToDateTime(strTime string, now time.Time) (time.Time, error) {
	layout := "15:04:05"
	hmsTime, err := time.ParseInLocation(layout, strTime, now.Location())
	if err != nil {
		return time.Time{}, err
	}
	return time.Date(now.Year(), now.Month(), now.Day(), hmsTime.Hour(), hmsTime.Minute(), hmsTime.Second(), 0, now.Location()), nil
}

func (Weekly) GetPeriodTimeRangeWithNow(startStrTime, stopStrTime string, _ int64, now time.Time, args map[string]string) (int, time.Time, time.Time, error) {
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startStrTime, now.Location())
	if err != nil {
		return 0, time.Time{}, time.Time{}, err
	}
	stopTime, err := time.ParseInLocation("2006-01-02 15:04:05", stopStrTime, now.Location())
	if err != nil {
		return 0, time.Time{}, time.Time{}, err
	}
	if now.Before(startTime) || now.After(stopTime) {
		return 0, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}

	weekStartStr, ok := args["start"]
	if !ok {
		return 0, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}
	weekStartHMS, err := Weekly{}.ConvertStringTimeToDateTime(weekStartStr, now)
	if err != nil {
		return 0, time.Time{}, time.Time{}, err
	}

	// Anchor to the most recent Monday at weekStartHMS time.
	offset := int(time.Monday - now.Weekday())
	if offset > 0 {
		offset -= 7
	}
	weekStart := time.Date(now.Year(), now.Month(), now.Day(), weekStartHMS.Hour(), weekStartHMS.Minute(), weekStartHMS.Second(), 0, now.Location()).AddDate(0, 0, offset)
	weekStop := weekStart.AddDate(0, 0, 7).Add(-time.Second)

	if weekStart.Before(startTime) {
		weekStart = startTime
	}
	if weekStop.After(stopTime) {
		weekStop = stopTime
	}
	if now.Before(weekStart) || now.After(weekStop) {
		return 0, time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}

	// Round to avoid off-by-one when DST shifts the week boundary.
	period := int(math.Round(weekStart.Sub(startTime).Hours() / 24 / 7))
	return period, weekStart, weekStop, nil
}

func (Weekly) GetPeriodTimeRange(period int, startStrTime, _ string, _ int64, now time.Time, args map[string]string) (time.Time, time.Time, error) {
	startTime, err := time.ParseInLocation("2006-01-02 15:04:05", startStrTime, now.Location())
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	weekStartStr, ok := args["start"]
	if !ok {
		return time.Time{}, time.Time{}, ErrTimeRangeNotFound
	}
	weekStartHMS, err := Weekly{}.ConvertStringTimeToDateTime(weekStartStr, startTime)
	if err != nil {
		return time.Time{}, time.Time{}, err
	}

	// Move to the correct Monday for the requested period.
	weekStart := weekStartHMS.AddDate(0, 0, period*7)
	weekStop := weekStart.AddDate(0, 0, 7).Add(-time.Second)
	return weekStart, weekStop, nil
}
