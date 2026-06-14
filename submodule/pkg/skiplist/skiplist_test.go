package skiplist

import (
	"testing"
)

type Int int

func (i Int) Less(other interface{}) bool {
	return i < other.(Int)
}

func TestRank(t *testing.T) {
	sl := New()
	// list := []int{5, 1, 7, 2, 3, 8, 10, 4}
	// for _, ele := range list {
	// 	sl.Insert(Int(ele))
	// }
	for i := 1; i <= 10; i++ {
		sl.Insert(Int(i))
	}
	for i := 1; i <= 10; i++ {
		if sl.GetRank(Int(i)) != i {
			t.Fatal()
		}
	}

	for i := 1; i <= 10; i++ {
		if sl.GetElementByRank(i).Value != Int(i) {
			t.Fatal()
		}
	}

	if sl.GetRank(Int(0)) != 0 || sl.GetRank(Int(11)) != 0 {
		t.Fatal()
	}

	if sl.GetElementByRank(11) != nil || sl.GetElementByRank(12) != nil {
		t.Fatal()
	}
}
