package rankdata

import (
	"testing"
	"time"
)

func mustParse(layout, s string) time.Time {
	t, err := time.ParseInLocation(layout, s, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestDailyGetPeriodTimeRangeWithNow(t *testing.T) {
	handler := Daily{}
	args := map[string]string{
		"start": "05:00:00",
		"end":   "04:59:59",
	}

	cases := []struct {
		name           string
		start          string
		stop           string
		now            time.Time
		wantPeriod     int
		wantStart      string
		wantEnd        string
		wantErr        bool
	}{
		{
			name:      "first day before daily start",
			start:     "2023-10-01 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-01 01:00:00"),
			wantErr:   true,
		},
		{
			name:       "first day after daily start",
			start:     "2023-10-01 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-01 06:00:00"),
			wantPeriod: 0,
			wantStart:  "2023-10-01 05:00:00",
			wantEnd:    "2023-10-02 04:59:59",
		},
		{
			name:      "first day before daily start same start",
			start:     "2023-10-01 05:00:00",
			stop:      "2023-10-30 05:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-01 04:00:00"),
			wantErr:   true,
		},
		{
			name:       "first day after daily start same start",
			start:     "2023-10-01 05:00:00",
			stop:      "2023-10-30 05:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-01 06:00:00"),
			wantPeriod: 0,
			wantStart:  "2023-10-01 05:00:00",
			wantEnd:    "2023-10-02 04:59:59",
		},
		{
			name:       "second day before daily end",
			start:     "2023-10-01 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-02 04:00:00"),
			wantPeriod: 0,
			wantStart:  "2023-10-01 05:00:00",
			wantEnd:    "2023-10-02 04:59:59",
		},
		{
			name:       "second day after daily start",
			start:     "2023-10-01 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-02 06:00:00"),
			wantPeriod: 1,
			wantStart:  "2023-10-02 05:00:00",
			wantEnd:    "2023-10-03 04:59:59",
		},
		{
			name:      "last day after stop",
			start:     "2023-10-01 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-30 01:00:00"),
			wantErr:   true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			period, start, end, err := handler.GetPeriodTimeRangeWithNow(c.start, c.stop, 0, c.now, args)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if period != c.wantPeriod {
				t.Errorf("period = %d, want %d", period, c.wantPeriod)
			}
			gotStart := start.Format("2006-01-02 15:04:05")
			gotEnd := end.Format("2006-01-02 15:04:05")
			if gotStart != c.wantStart {
				t.Errorf("start = %s, want %s", gotStart, c.wantStart)
			}
			if gotEnd != c.wantEnd {
				t.Errorf("end = %s, want %s", gotEnd, c.wantEnd)
			}
		})
	}
}

func TestDailyGetPeriodTimeRange(t *testing.T) {
	handler := Daily{}
	args := map[string]string{
		"start": "05:00:00",
		"end":   "04:59:59",
	}

	cases := []struct {
		name      string
		period    int
		start     string
		now       time.Time
		wantStart string
		wantEnd   string
		wantErr   bool
	}{
		{
			name:      "period 0 first day",
			period:    0,
			start:     "2023-10-01 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-01 06:00:00"),
			wantStart: "2023-10-01 05:00:00",
			wantEnd:   "2023-10-02 04:59:59",
		},
		{
			name:      "period 1 second day",
			period:    1,
			start:     "2023-10-01 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-02 06:00:00"),
			wantStart: "2023-10-02 05:00:00",
			wantEnd:   "2023-10-03 04:59:59",
		},
		{
			name:      "period 27 near end",
			period:    27,
			start:     "2023-10-01 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-29 04:00:00"),
			wantStart: "2023-10-28 05:00:00",
			wantEnd:   "2023-10-29 04:59:59",
		},
		{
			name:      "period 28 last valid",
			period:    28,
			start:     "2023-10-01 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-29 06:00:00"),
			wantStart: "2023-10-29 05:00:00",
			wantEnd:   "2023-10-30 04:59:59",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, end, err := handler.GetPeriodTimeRange(c.period, c.start, "", 0, c.now, args)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			gotStart := start.Format("2006-01-02 15:04:05")
			gotEnd := end.Format("2006-01-02 15:04:05")
			if gotStart != c.wantStart {
				t.Errorf("start = %s, want %s", gotStart, c.wantStart)
			}
			if gotEnd != c.wantEnd {
				t.Errorf("end = %s, want %s", gotEnd, c.wantEnd)
			}
		})
	}
}

func TestWeeklyGetPeriodTimeRangeWithNow(t *testing.T) {
	handler := Weekly{}
	args := map[string]string{
		"start": "09:00:00",
	}

	cases := []struct {
		name       string
		start      string
		stop       string
		now        time.Time
		wantPeriod int
		wantStart  string
		wantEnd    string
		wantErr    bool
	}{
		{
			name:      "before activity start",
			start:     "2023-10-02 00:00:00", // Monday
			stop:      "2023-10-30 00:00:00", // Monday
			now:       mustParse("2006-01-02 15:04:05", "2023-10-01 10:00:00"), // Sunday before
			wantErr:   true,
		},
		{
			name:       "first week Monday inside",
			start:     "2023-10-02 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-02 10:00:00"),
			wantPeriod: 0,
			wantStart:  "2023-10-02 09:00:00",
			wantEnd:    "2023-10-09 08:59:59",
		},
		{
			name:       "second week Wednesday",
			start:     "2023-10-02 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-11 10:00:00"),
			wantPeriod: 1,
			wantStart:  "2023-10-09 09:00:00",
			wantEnd:    "2023-10-16 08:59:59",
		},
		{
			name:      "after activity stop",
			start:     "2023-10-02 00:00:00",
			stop:      "2023-10-30 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-30 10:00:00"),
			wantErr:   true,
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			period, start, end, err := handler.GetPeriodTimeRangeWithNow(c.start, c.stop, 0, c.now, args)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if period != c.wantPeriod {
				t.Errorf("period = %d, want %d", period, c.wantPeriod)
			}
			gotStart := start.Format("2006-01-02 15:04:05")
			gotEnd := end.Format("2006-01-02 15:04:05")
			if gotStart != c.wantStart {
				t.Errorf("start = %s, want %s", gotStart, c.wantStart)
			}
			if gotEnd != c.wantEnd {
				t.Errorf("end = %s, want %s", gotEnd, c.wantEnd)
			}
		})
	}
}

func TestWeeklyGetPeriodTimeRange(t *testing.T) {
	handler := Weekly{}
	args := map[string]string{
		"start": "09:00:00",
	}

	cases := []struct {
		name      string
		period    int
		start     string
		now       time.Time
		wantStart string
		wantEnd   string
		wantErr   bool
	}{
		{
			name:      "period 0 first week",
			period:    0,
			start:     "2023-10-02 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-02 10:00:00"),
			wantStart: "2023-10-02 09:00:00",
			wantEnd:   "2023-10-09 08:59:59",
		},
		{
			name:      "period 1 second week",
			period:    1,
			start:     "2023-10-02 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-09 10:00:00"),
			wantStart: "2023-10-09 09:00:00",
			wantEnd:   "2023-10-16 08:59:59",
		},
		{
			name:      "period 3 fourth week",
			period:    3,
			start:     "2023-10-02 00:00:00",
			now:       mustParse("2006-01-02 15:04:05", "2023-10-23 10:00:00"),
			wantStart: "2023-10-23 09:00:00",
			wantEnd:   "2023-10-30 08:59:59",
		},
	}

	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			start, end, err := handler.GetPeriodTimeRange(c.period, c.start, "", 0, c.now, args)
			if c.wantErr {
				if err == nil {
					t.Fatalf("expected error, got none")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			gotStart := start.Format("2006-01-02 15:04:05")
			gotEnd := end.Format("2006-01-02 15:04:05")
			if gotStart != c.wantStart {
				t.Errorf("start = %s, want %s", gotStart, c.wantStart)
			}
			if gotEnd != c.wantEnd {
				t.Errorf("end = %s, want %s", gotEnd, c.wantEnd)
			}
		})
	}
}

func TestRankDataValidateAndApply(t *testing.T) {
	// Reset global state for this test.
	cfg.mu.Lock()
	cfg.source = map[string]RankConfig{}
	cfg.backup = map[string]RankConfig{}
	cfg.validByteData = nil
	cfg.mu.Unlock()

	good := []byte(`{
		"1": {"rankCnt": 100, "showCnt": 50, "lowest": 10, "start": "2023-10-01 00:00:00", "stop": "2023-10-30 00:00:00"}
	}`)

	_, err := cfg.Validate(good)
	if err != nil {
		t.Fatalf("Validate good data: unexpected error: %v", err)
	}

	if err := cfg.Apply(good); err != nil {
		t.Fatalf("Apply good data: unexpected error: %v", err)
	}

	rc, err := GetRankConfig("1")
	if err != nil {
		t.Fatalf("GetRankConfig: unexpected error: %v", err)
	}
	if rc.RankCnt != 100 {
		t.Errorf("RankCnt = %d, want 100", rc.RankCnt)
	}
	if rc.Start != "2023-10-01 00:00:00" {
		t.Errorf("Start = %s, want 2023-10-01 00:00:00", rc.Start)
	}

	bad := []byte(`{
		"1": {"rankCnt": 0, "showCnt": 50, "lowest": 10, "start": "2023-10-01 00:00:00", "stop": "2023-10-30 00:00:00"}
	}`)
	_, err = cfg.Validate(bad)
	if err == nil {
		t.Fatal("Validate bad data: expected error, got none")
	}
}

func TestRankDataRollback(t *testing.T) {
	cfg.mu.Lock()
	cfg.source = map[string]RankConfig{}
	cfg.backup = map[string]RankConfig{}
	cfg.validByteData = nil
	cfg.mu.Unlock()

	first := []byte(`{
		"1": {"rankCnt": 100, "showCnt": 50, "lowest": 10, "start": "2023-10-01 00:00:00", "stop": "2023-10-30 00:00:00"}
	}`)
	if err := cfg.Apply(first); err != nil {
		t.Fatalf("Apply first: %v", err)
	}

	second := []byte(`{
		"1": {"rankCnt": 200, "showCnt": 50, "lowest": 10, "start": "2023-10-01 00:00:00", "stop": "2023-10-30 00:00:00"}
	}`)
	if err := cfg.Apply(second); err != nil {
		t.Fatalf("Apply second: %v", err)
	}

	rc, _ := GetRankConfig("1")
	if rc.RankCnt != 200 {
		t.Fatalf("before rollback RankCnt = %d, want 200", rc.RankCnt)
	}

	cfg.Rollback()
	rc, _ = GetRankConfig("1")
	if rc.RankCnt != 100 {
		t.Fatalf("after rollback RankCnt = %d, want 100", rc.RankCnt)
	}
}
