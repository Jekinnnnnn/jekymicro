package snowflake

import (
	"fmt"
	"testing"
)

func TestGoroutinesGenerate(t *testing.T) {
	args := SnowFlakeInitArgs{
		TimeDeltaBit: 32,
		NodeBit:      8,
		SequenceBit:  23,
		NodeID:       1,
		// Lock:         true,
	}
	genID := NewSnowFlakeIDGenerator(args)

	idChan := make(chan uint64, 100)
	goTestFunc := func(output chan uint64, gen func() uint64) {
		for i := 0; i < 10; i++ {
			id := gen()
			fmt.Println("gen id", id)
			output <- id
		}
		fmt.Println("gen finish")
	}

	for i := 0; i < 1; i++ {
		go goTestFunc(idChan, genID)
	}

	cnt := 0
	record := make(map[uint64]bool)
	for {
		if cnt >= 1*10 {
			break
		}
		newID := <-idChan
		if _, ok := record[newID]; !ok {
			record[newID] = true
		} else {
			panic(fmt.Errorf("newID=%d duplicate", newID))
		}
		cnt++
	}
	fmt.Println("test finish")
}
