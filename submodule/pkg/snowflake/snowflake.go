package snowflake

import (
	"errors"
	"sync"
	utilDate "github.com/jekymicro/jekymicro/submodule/pkg/util/date"
)

const (
	DEFAULT_TIME_DELTA_BIT uint64 = 32
	DEFAULT_NODE_BIT       uint64 = 10
	DEFAULT_SEQUENCE_BIT   uint64 = 21
	DEFAULT_BASE_TIME      int64  = 1634022000 // 2021/10/12 15:00:00
)

type SnowFlakeInitArgs struct {
	TimeDeltaBit uint64
	NodeBit      uint64
	SequenceBit  uint64
	BaseTime     int64
	NodeID       uint64
	Lock         bool
}

func LockWrapper(f func() uint64) func() uint64 {
	lock := new(sync.Mutex)
	return func() uint64 {
		lock.Lock()
		defer lock.Unlock()
		return f()
	}
}

func NewSnowFlakeIDGenerator(args SnowFlakeInitArgs) func() uint64 {
	timeDeltaBit := DEFAULT_TIME_DELTA_BIT
	if args.TimeDeltaBit != 0 {
		timeDeltaBit = args.TimeDeltaBit
	}
	nodeBit := DEFAULT_NODE_BIT
	if args.NodeBit != 0 {
		nodeBit = args.NodeBit
	}
	sequenceBit := DEFAULT_SEQUENCE_BIT
	if args.SequenceBit != 0 {
		sequenceBit = args.SequenceBit
	}
	if timeDeltaBit+nodeBit+sequenceBit != 63 {
		panic(errors.New("NewSnowFlakeIDGenerator fail.bit error"))
	}
	baseTime := DEFAULT_BASE_TIME
	if args.BaseTime != 0 {
		baseTime = args.BaseTime
	}
	now := utilDate.NowUnixTimeStamp()
	// for go test
	// now := time.Now().Local().Unix()
	if baseTime > now {
		panic(errors.New("NewSnowFlakeIDGenerator fail.base time > now"))
	}

	nodeBitShift := sequenceBit
	timeDeltaBitShift := nodeBitShift + nodeBit
	sequenceMask := uint64(1)<<sequenceBit - 1
	lastGenTimeStamp := now
	curSequence := uint64(0)

	getNextGenTimeStamp := func(lastTime int64) int64 {
		// for go test
		// nextTimeStamp := time.Now().Local().Unix()
		nextTimeStamp := utilDate.NowUnixTimeStamp()
		// if current time used up and still in this second,use future second
		if nextTimeStamp <= lastTime {
			nextTimeStamp = lastTime + 1
		}
		return nextTimeStamp
	}

	genID := func() uint64 {
		// for go test
		// now := time.Now().Local().Unix()
		now := utilDate.NowUnixTimeStamp()
		if lastGenTimeStamp >= now {
			curSequence = (curSequence + 1) & sequenceMask
			// current second sequence used up
			if curSequence == 0 {
				now = getNextGenTimeStamp(lastGenTimeStamp)
			}
		} else {
			// next second
			curSequence = 0
		}
		genTimeStamp := int64(0)
		if lastGenTimeStamp > now {
			// lastGenTimeStamp is perhaps a future time
			genTimeStamp = lastGenTimeStamp
		} else {
			genTimeStamp = now
			lastGenTimeStamp = now
		}
		return (uint64(genTimeStamp-baseTime) << timeDeltaBitShift) | args.NodeID<<nodeBitShift | (curSequence)
	}
	if args.Lock {
		return LockWrapper(genID)
	} else {
		return genID
	}
}
