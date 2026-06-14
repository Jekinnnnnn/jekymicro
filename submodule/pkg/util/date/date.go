package date

import (
	"errors"
	"math"
	"time"

	"github.com/golang/protobuf/ptypes/timestamp"
	timestamppb "google.golang.org/protobuf/types/known/timestamppb"
)

var (
	NilTime              time.Time = time.Time{}
	ErrTimeRangeNotFound error     = errors.New("time range not found")
)

func IsNowDateAheadTimeStampDate(ts int64) bool {
	nextDay := GetNextNaturalDayTime(time.Unix(ts, 0).Local(), 0, 0, 0)
	return !time.Now().Before(nextDay)
}

func TimeToDateTime(t time.Time) time.Time {
	timeString, _ := time.ParseInLocation("2006-01-02", t.Format("2006-01-02"), time.Local)
	return timeString
}

func StringToDateTime(s string) time.Time {
	timeString, _ := time.ParseInLocation("2006-01-02", s, time.Local)
	return timeString
}

func TimeToDateString(t time.Time) string {
	return t.Format("2006-01-02")
}

func DateSecondTimeToDateString(t time.Time) string {
	return t.Format("2006-01-02 15:04:05")
}

func DateStringToDateSecondTime(s string) (t time.Time) {
	timeString, _ := time.ParseInLocation("2006-01-02", s, time.Local)
	return timeString
}

func DateSecondStringToDateSecondTime(s string) (t time.Time) {
	timeString, _ := time.ParseInLocation("2006-01-02 15:04:05", s, time.Local)
	return timeString
}

func NowUnixTimeStamp() int64 {
	return time.Now().Local().Unix()
}

func NowUnixMillisecondsTimeStamp() int64 {
	return time.Now().UnixNano() / 1e6
}

func NowYMDHMSDateString() string {
	now := time.Now().Local()
	return DateSecondTimeToDateString(now)
}

func IsSameNaturalDayTimeStamp(lhsTs int64, rhsTs int64) bool {
	lhsDayTimeStruct := time.Unix(lhsTs, 0).Local()
	rhsDayTimeStruct := time.Unix(rhsTs, 0).Local()

	lhsYear, lhsMonth, lhsDay := lhsDayTimeStruct.Date()
	rhsYear, rhsMonth, rhsDay := rhsDayTimeStruct.Date()
	if lhsYear == rhsYear &&
		lhsMonth == rhsMonth &&
		lhsDay == rhsDay {
		return true
	} else {
		return false
	}
}

func StringToYMDHMSTimeInUTC8(s string) (time.Time, error) {
	layout := "2006-01-02 15:04:05 -0700"
	t, err := time.Parse(layout, s+" +0800")
	return t, err
}

func YMDHMSTimeToDateString(t time.Time) string {
	return t.Format("2006-01-02 00:00:00")
}

func GetDateTimeStamp() int64 {
	today, _ := time.ParseInLocation("2006-01-02", time.Now().Format("2006-01-02"), time.Local)
	return today.Unix()
}

func GetDateTimeCeilDayInterval(lhsDate time.Time, rhsDate time.Time) int {
	return int(math.Ceil(math.Abs(lhsDate.Sub(rhsDate).Hours() / 24)))
}

func GetDateTimeFloorDayInterval(lhsDate time.Time, rhsDate time.Time) int {
	return int(math.Floor(math.Abs(lhsDate.Sub(rhsDate).Hours() / 24)))
}

func GetDateTimeNaturalDayInterval(lhsDate time.Time, rhsDate time.Time) int {
	var earlierDate time.Time
	var laterDate time.Time
	if lhsDate.Before(rhsDate) {
		earlierDate = lhsDate
		laterDate = rhsDate
	} else {
		laterDate = rhsDate
		earlierDate = lhsDate
	}
	earlierZeroDate := time.Date(earlierDate.Year(), earlierDate.Month(), earlierDate.Day(), 0, 0, 0, 0, time.Local)
	laterZeroDate := time.Date(laterDate.Year(), laterDate.Month(), laterDate.Day(), 0, 0, 0, 0, time.Local)
	interval := GetDateTimeFloorDayInterval(earlierZeroDate, laterZeroDate)
	if laterDate.After(laterZeroDate) {
		return interval + 1
	} else {
		return interval
	}
}

func GetTimeStampCeilDayInterval(lhsTs int64, rhsTs int64) int {
	secInterval := lhsTs - rhsTs
	return int(math.Ceil(float64(secInterval) / float64(86400)))
}

func GetTimeStampFloorDayInterval(lhsTs int64, rhsTs int64) int {
	secInterval := lhsTs - rhsTs
	return int(math.Floor(float64(secInterval) / float64(86400)))
}

func TimeStampToDateTime(ts int64) time.Time {
	t, _ := time.ParseInLocation("2006-01-02", time.Unix(ts, 0).Local().Format("2006-01-02"), time.Local)
	return t
}

func GetNextNaturalDayTime(base time.Time, hour int, min, sec int) time.Time {
	retTime := time.Date(base.Year(), base.Month(), base.Day(), hour, min, sec, 0, time.Local)
	if base.After(retTime) || base.Equal(retTime) {
		retTime = retTime.AddDate(0, 0, 1)
	}
	return retTime
}

func GetNextNaturalDayTimeStamp(base time.Time, hour int, min, sec int) int64 {
	time := GetNextNaturalDayTime(base, hour, min, sec)
	return time.Unix()
}

func GetNextNaturalWeekTime(base time.Time, day time.Weekday, hour int, min int, sec int) time.Time {
	deltaDay := int(day - base.Weekday())
	retTime := time.Date(base.Year(), base.Month(), base.Day(), hour, min, sec, 0, time.Local)
	if deltaDay == 0 {
		if base.After(retTime) || base.Equal(retTime) {
			retTime = retTime.AddDate(0, 0, 7)
		}
	} else if deltaDay > 0 {
		retTime = retTime.AddDate(0, 0, deltaDay)
	} else {
		retTime = retTime.AddDate(0, 0, deltaDay+7)
	}
	return retTime
}

func GetNextNaturalWeekTimeStamp(base time.Time, day time.Weekday, hour int, min int, sec int) int64 {
	time := GetNextNaturalWeekTime(base, day, hour, min, sec)
	return time.Unix()
}

func GetTimeStampFromProtoTime(t time.Time) (ts *timestamp.Timestamp) {
	return timestamppb.New(t)
}

func GetProtoTimeFromTimeStamp(ts *timestamp.Timestamp) (t time.Time) {
	return ts.AsTime()
}

func GetNextNaturalDayMomentInterval(base time.Time, hour int, min int, sec int) int64 {
	baseTimeStamp := base.Unix()
	nextTimeStamp := GetNextNaturalDayTimeStamp(base, hour, min, sec)
	var interval int64
	if baseTimeStamp >= nextTimeStamp {
		interval = baseTimeStamp - nextTimeStamp
	} else {
		interval = nextTimeStamp - baseTimeStamp
	}
	return interval
}

func GetNextNaturalWeekMomentInterval(base time.Time, day time.Weekday, hour int, min int, sec int) int64 {
	baseTimeStamp := base.Unix()
	nextimeStamp := GetNextNaturalWeekTimeStamp(base, day, hour, min, sec)
	var interval int64
	if baseTimeStamp >= nextimeStamp {
		interval = baseTimeStamp - nextimeStamp
	} else {
		interval = nextimeStamp - baseTimeStamp
	}
	return interval
}

func GetCurrentNaturalWeekTime(t time.Time, targetDay time.Weekday, hour int, min int, sec int) time.Time {
	dayObj := time.Date(t.Year(), t.Month(), t.Day(), hour, min, sec, 0, t.Location())
	if t.Weekday() == targetDay {
		//修改hour、min、sec = 0后格式化
		return dayObj
	}
	offset := int(targetDay - t.Weekday())
	if offset > 0 {
		offset -= 7
	}
	return dayObj.AddDate(0, 0, offset)
}

func GetCurrentNaturalWeekDate(t time.Time, fmtStr string, targetDay time.Weekday) (dayStr string) {
	dayObj := time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
	if t.Weekday() == targetDay {
		//修改hour、min、sec = 0后格式化
		dayStr = t.Format(fmtStr)
	} else {
		offset := int(targetDay - t.Weekday())
		if offset > 0 {
			offset -= 7
		}
		dayStr = dayObj.AddDate(0, 0, offset).Format(fmtStr)
	}
	return
}

func GetTimeRangePeriod(now time.Time, start time.Time, stop time.Time, interval int64) (period int, periodStart time.Time, periodStop time.Time, err error) {
	err = errors.New("now isn't in time range")
	if now.Before(start) {
		return
	}
	if now.After(stop) {
		return
	}
	err = nil
	if interval == 0 {
		periodStart = start
		periodStop = stop
		return
	}
	timeDiff := int64(now.Sub(start).Seconds())
	period = int(timeDiff / interval)
	periodIntervalSecond := time.Second * time.Duration(interval*int64(period))
	periodStart = start.Add(periodIntervalSecond)
	periodStop = periodStart.Add(time.Second * time.Duration(interval-1))
	if periodStop.After(stop) {
		periodStop = stop
	}
	return
}

func GetSpecificPeriodTimeRange(period int, start time.Time, stop time.Time, interval int64) (periodStart time.Time, periodStop time.Time) {
	if interval == 0 {
		periodStart = start
		periodStop = stop
		return
	}
	periodIntervalSecond := time.Second * time.Duration(interval*int64(period))
	periodStart = start.Add(periodIntervalSecond)
	periodStop = periodStart.Add(time.Second * time.Duration(interval-1))
	if periodStop.After(stop) {
		periodStop = stop
	}
	return
}

func StringTimeToNowHMSDateTime(strTime string, now time.Time) (time.Time, error) {
	layout := "15:04:05"
	location := now.Location()
	hmsTime, err := time.ParseInLocation(layout, strTime, location)
	if err != nil {
		return time.Time{}, err
	}
	convertTime := time.Date(now.Year(), now.Month(), now.Day(), hmsTime.Hour(), hmsTime.Minute(), hmsTime.Second(), 0, location)
	return convertTime, nil
}

func StringTimeToYMDHMSTimeWithNow(s string, now time.Time) (time.Time, error) {
	layout := "2006-01-02 15:04:05"
	date, err := time.ParseInLocation(layout, s, now.Location())
	return date, err
}

// startStrTime=2023-02-02 00:00:00,stopStrStime=2023-03-02 00:00:00,dayStartStrTime=09:00:00,dayStopStrTime=19:00:00
func GetSameDayTimeRangeWithNow(startStrTime string, stopStrTime string, dayStartStrTime string, dayStopStrTime string, now time.Time) (int, time.Time, time.Time, error) {
	period := 0
	startTime, err := StringTimeToYMDHMSTimeWithNow(startStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	stopTime, err := StringTimeToYMDHMSTimeWithNow(stopStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	if now.Before(startTime) {
		return period, NilTime, NilTime, ErrTimeRangeNotFound
	}
	if now.After(stopTime) {
		return period, NilTime, NilTime, ErrTimeRangeNotFound
	}
	period = int(now.Sub(startTime).Hours()) / 24
	dailyStartTime, err := StringTimeToNowHMSDateTime(dayStartStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	dailyEndTime, err := StringTimeToNowHMSDateTime(dayStopStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	if now.After(dailyEndTime) {
		period++
		dailyStartTime = dailyStartTime.AddDate(0, 0, 1)
		dailyEndTime = dailyEndTime.AddDate(0, 0, 1)
	}
	if dailyStartTime.After(stopTime) {
		return period, NilTime, NilTime, ErrTimeRangeNotFound
	}
	if dailyEndTime.After(stopTime) {
		dailyEndTime = stopTime
	}
	return period, dailyStartTime, dailyEndTime, nil
}

// startStrTime=2023-02-02 00:00:00,dayStartStrTime=09:00:00,dayStopStrTime=19:00:00
func GetSameDayPeriodTimeRange(startStrTime string, dayStartStrTime string, dayStopStrTime string, period int, now time.Time) (time.Time, time.Time, error) {
	startTime, err := StringTimeToYMDHMSTimeWithNow(startStrTime, now)
	if err != nil {
		return NilTime, NilTime, err
	}
	startTime = startTime.AddDate(0, 0, period)
	dailyStartTime, err := StringTimeToNowHMSDateTime(dayStartStrTime, startTime)
	if err != nil {
		return NilTime, NilTime, err
	}
	dailyStopTime, err := StringTimeToNowHMSDateTime(dayStopStrTime, startTime)
	if err != nil {
		return NilTime, NilTime, err
	}
	return dailyStartTime, dailyStopTime, nil
}

// startStrTime=2023-02-02 00:00:00,stopStrStime=2023-03-02 00:00:00,dayStartStrTime=09:00:00,dayStopStrTime=19:00:00
func GetCrossDayTimeRangeWithNow(startStrTime string, stopStrTime string, dayStartStrTime string, dayStopStrTime string, now time.Time) (int, time.Time, time.Time, error) {
	period := 0
	startTime, err := StringTimeToYMDHMSTimeWithNow(startStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	stopTime, err := StringTimeToYMDHMSTimeWithNow(stopStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}

	if now.Before(startTime) {
		return period, NilTime, NilTime, ErrTimeRangeNotFound
	}
	if now.After(stopTime) {
		return period, NilTime, NilTime, ErrTimeRangeNotFound
	}
	dailyStartTime, err := StringTimeToNowHMSDateTime(dayStartStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	dailyEndTime, err := StringTimeToNowHMSDateTime(dayStopStrTime, now)
	if err != nil {
		return period, NilTime, NilTime, err
	}
	dailyEndTime = GetNextNaturalDayTime(now, dailyEndTime.Hour(), dailyEndTime.Minute(), dailyEndTime.Second())
	if startTime.Before(dailyStartTime) || startTime.Equal(dailyStartTime) { // 大周期 <= 小周期
		if TimeToDateString(startTime) == TimeToDateString(dailyStartTime) { // 活动第一天
			if now.Before(dailyStartTime) { // 第一天，小活动还没到点开
				return period, NilTime, NilTime, ErrTimeRangeNotFound
			} else if dailyEndTime.Day() == now.Day() && now.Before(dailyEndTime) { // 第一天活动0点开， 5点 ~ 4点59  现在6点，取今天开始第一期
				dailyEndTime = dailyEndTime.AddDate(0, 0, 1)
			}
		} else if now.Day() == dailyEndTime.Day() { // 活动第二天起，某天6点，5点~4点59  取昨天那期
			dailyStartTime = dailyStartTime.AddDate(0, 0, -1)
		}
	} else {
		// 特殊情况，活动第一天 生成的小周期比大周期前，采用大周期开始时间，结束时间后移
		dailyStartTime = startTime
	}
	// period = int(dailyStartTime.Sub(startTime).Hours()) / 24
	// 取0点，作为基准对比，因为dailyStartTime可能会被替换成更小的周期，导致不足一天
	period = int(TimeToDateTime(dailyStartTime).Sub(TimeToDateTime(startTime)).Hours()) / 24

	if dailyStartTime.After(stopTime) {
		return period, NilTime, NilTime, ErrTimeRangeNotFound
	}
	if dailyEndTime.After(stopTime) {
		dailyEndTime = stopTime
	}
	return period, dailyStartTime, dailyEndTime, nil
}

// startStrTime=2023-02-02 00:00:00,dayStartStrTime=09:00:00,dayStopStrTime=19:00:00
func GetCrossDayPeriodTimeRange(startStrTime string, dayStartStrTime string, dayStopStrTime string, period int, now time.Time) (time.Time, time.Time, error) {
	startTime, err := StringTimeToYMDHMSTimeWithNow(startStrTime, now)
	if err != nil {
		return NilTime, NilTime, err
	}

	startTime = startTime.AddDate(0, 0, period)
	dailyStartTime, err := StringTimeToNowHMSDateTime(dayStartStrTime, startTime)
	if err != nil {
		return NilTime, NilTime, err
	}
	dailyStopTime, err := StringTimeToNowHMSDateTime(dayStopStrTime, startTime)
	if err != nil {
		return NilTime, NilTime, err
	}
	dailyStopTime = GetNextNaturalDayTime(dailyStartTime, dailyStopTime.Hour(), dailyStopTime.Minute(), dailyStopTime.Second())
	if dailyStartTime.Before(startTime) {
		if period == 0 {
			dailyStartTime = startTime
		}
	}

	return dailyStartTime, dailyStopTime, nil
}
