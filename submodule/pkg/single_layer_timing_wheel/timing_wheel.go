package timing_wheel

import (
	"sync"
	"time"
)

var (
	timerPool = sync.Pool{
		New: func() interface{} {
			return new(Timer)
		},
	}
)

type Timer struct {
	C        chan struct{}
	slot     int
	round    int
	deferCnt int
}

type TimingWheel struct {
	sync.Mutex
	interval   time.Duration
	ticker     *time.Ticker
	slots      [][]*Timer
	currentPos int
	slotNum    int
	stop       chan struct{}
}

func NewTimingWheel(interval time.Duration, slotNum int) *TimingWheel {
	tw := &TimingWheel{
		interval:   interval,
		ticker:     time.NewTicker(interval),
		slots:      make([][]*Timer, slotNum),
		currentPos: 0,
		slotNum:    slotNum,
		stop:       make(chan struct{}),
	}
	for i := 0; i < slotNum; i++ {
		tw.slots[i] = make([]*Timer, 0)
	}

	go tw.run()
	return tw
}

func (tw *TimingWheel) run() {
	for {
		select {
		case <-tw.ticker.C:
			tw.onTick()
		case <-tw.stop:
			tw.ticker.Stop()
			return
		}
	}
}

func (tw *TimingWheel) onTick() {
	tw.Lock()
	processingPos := tw.currentPos
	tasksToProcess := tw.slots[processingPos]
	tw.slots[processingPos] = nil
	tw.currentPos = (processingPos + 1) % tw.slotNum
	tw.Unlock()

	if len(tasksToProcess) == 0 {
		return
	}
	deadline := time.Now().Add(tw.interval * 9 / 10)
	relocateIdx := 0
	var tasksToNext []*Timer

	const checkInterval = 16
	checkCounter := checkInterval
	timeoutFlag := false
	for _, timer := range tasksToProcess {
		if timer.round > 0 {
			timer.round--
			// Reset deferred flag since this is a scheduled wait, not a processing delay.
			timer.deferCnt = 0
			tasksToProcess[relocateIdx] = timer
			relocateIdx++
			continue
		}

		if timeoutFlag {
			if timer.deferCnt > tw.slotNum {
				timer.C = nil
				timer.deferCnt = 0
				timerPool.Put(timer)
			} else {
				timer.deferCnt++
				if tasksToNext == nil {
					tasksToNext = make([]*Timer, 0, len(tasksToProcess)-relocateIdx)
				}
				tasksToNext = append(tasksToNext, timer)
			}
			continue
		}

		select {
		case timer.C <- struct{}{}:
			timer.C = nil
			timer.deferCnt = 0
			timerPool.Put(timer)
		default:
			// Receiver not ready.
			if timer.deferCnt > tw.slotNum {
				// Already wait a round once, drop it.
				timer.C = nil
				timer.deferCnt = 0
				timerPool.Put(timer)
			} else {
				// Defer for the first time.
				timer.deferCnt++
				if tasksToNext == nil {
					tasksToNext = make([]*Timer, 0, len(tasksToProcess)-relocateIdx)
				}
				tasksToNext = append(tasksToNext, timer)
			}
		}
		checkCounter--
		if checkCounter == 0 {
			if time.Now().After(deadline) {
				timeoutFlag = true
			} else {
				checkCounter = checkInterval
			}
		}
	}

	tasksToRelocate := tasksToProcess[:relocateIdx]
	if len(tasksToRelocate) > 0 || len(tasksToNext) > 0 {
		tw.Lock()
		if len(tasksToRelocate) > 0 {
			tw.slots[processingPos] = append(tw.slots[processingPos], tasksToRelocate...)
		}
		if len(tasksToNext) > 0 {
			tw.slots[tw.currentPos] = append(tw.slots[tw.currentPos], tasksToNext...)
		}
		tw.Unlock()
	}
}

func (tw *TimingWheel) AddTimer(duration time.Duration) *Timer {
	timer := timerPool.Get().(*Timer)
	if timer.C == nil {
		timer.C = make(chan struct{})
	}

	totalTicks := int(duration / tw.interval)
	if totalTicks < 0 {
		totalTicks = 0
	}

	tw.Lock()
	defer tw.Unlock()

	timer.round = totalTicks / tw.slotNum
	pos := (tw.currentPos + totalTicks) % tw.slotNum
	timer.slot = pos
	timer.deferCnt = 0

	tw.slots[pos] = append(tw.slots[pos], timer)
	return timer
}

func (tw *TimingWheel) Stop() {
	tw.stop <- struct{}{}
}
