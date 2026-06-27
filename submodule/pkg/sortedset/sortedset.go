package sortedset

import (
	skiplist "github.com/jekymicro/jekymicro/submodule/pkg/skiplist"
)

type ISortElement interface {
	skiplist.Interface
	GetID() string
}

type SortedSet struct {
	member map[string]*skiplist.Element
	sl     *skiplist.SkipList
}

func New() *SortedSet {
	return &SortedSet{
		member: make(map[string]*skiplist.Element),
		sl:     skiplist.New(),
	}
}

func (ss *SortedSet) Get(ID string) (skiplist.Interface, bool) {
	old, ok := ss.member[ID]
	if !ok {
		return nil, ok
	}
	return old.Value, ok
}

func (ss *SortedSet) Insert(ele ISortElement) int {
	ID := ele.GetID()
	old, ok := ss.member[ID]
	if ok {
		if !old.Value.Less(ele) && !ele.Less(old.Value) {
			// equal
			return ss.sl.GetRank(old.Value)
		}
		ss.sl.Remove(old)
	}
	new, rank := ss.sl.Insert(ele)
	ss.member[ID] = new
	return rank
}

func (ss *SortedSet) Remove(ID string, afterRemove func(interface{})) interface{} {
	ele, ok := ss.member[ID]
	if !ok {
		return nil
	}
	value := ss.sl.Remove(ele)
	delete(ss.member, ID)
	if afterRemove != nil {
		afterRemove(value)
	}
	return value
}

func (ss *SortedSet) Len() int {
	return ss.sl.Len()
}

func (ss *SortedSet) RemoveLastN(n int, afterRemove func(interface{})) {
	last := ss.sl.Back()
	for i := 0; i < n; i++ {
		if last == nil {
			break
		}
		ID := last.Value.(ISortElement).GetID()
		ss.Remove(ID, afterRemove)
		last = last.Prev()
	}
}

func (ss *SortedSet) GetTopN(n int) []interface{} {
	list := make([]interface{}, 0)
	var top *skiplist.Element
	for i := 0; i < n; i++ {
		top = ss.sl.Front()
		if top == nil {
			break
		}
		list = append(list, top.Value)
		top = top.Next()
	}
	return list
}

func (ss *SortedSet) GetLastN(n int) []interface{} {
	list := make([]interface{}, 0)
	var last *skiplist.Element
	for i := 0; i < n; i++ {
		last = ss.sl.Back()
		if last == nil {
			break
		}
		list = append(list, last.Value)
		last = last.Prev()
	}
	return list
}

// return 0 means not exist
func (ss *SortedSet) GetRankByID(ID string) int {
	member, ok := ss.member[ID]
	if !ok {
		return 0
	}
	return ss.sl.GetRank(member.Value)
}

// return 0 means not exist
func (ss *SortedSet) GetRankByValue(v ISortElement) int {
	return ss.sl.GetRank(v)
}

func (ss *SortedSet) GetRankRangeValue(start int, step int) []interface{} {
	list := make([]interface{}, 0)
	var ele *skiplist.Element
	ele = ss.sl.GetElementByRank(start)
	for i := 0; i < step; i++ {
		if ele == nil {
			return list
		}
		list = append(list, ele.Value)
		ele = ele.Next()
	}
	return list
}

func (ss *SortedSet) GetTopAndBottomByID(ID string, topN int, bottomN int) ([]interface{}, []interface{}) {
	topList := make([]interface{}, 0)
	bottomList := make([]interface{}, 0)

	ele, ok := ss.member[ID]
	if !ok {
		return topList, bottomList
	}

	top := ele.Prev()
	for i := 0; i < topN; i++ {
		if top == nil {
			break
		}
		topList = append(topList, top.Value)
		top = top.Prev()
	}

	bottom := ele.Next()
	for i := 0; i < bottomN; i++ {
		if bottom == nil {
			break
		}
		bottomList = append(bottomList, bottom.Value)
		bottom = bottom.Next()
	}
	return topList, bottomList
}

func (ss *SortedSet) GetTopAndBottomByRank(rank int, topN int, bottomN int) ([]interface{}, []interface{}) {
	topList := make([]interface{}, 0)
	bottomList := make([]interface{}, 0)

	ele := ss.sl.GetElementByRank(rank)
	if ele == nil {
		return topList, bottomList
	}

	top := ele.Prev()
	for i := 0; i < topN; i++ {
		if top == nil {
			break
		}
		topList = append(topList, top.Value)
		top = top.Prev()
	}

	bottom := ele.Next()
	for i := 0; i < bottomN; i++ {
		if bottom == nil {
			break
		}
		bottomList = append(bottomList, bottom.Value)
		bottom = bottom.Next()
	}
	return topList, bottomList
}

func (ss *SortedSet) ForRange(start int, step int, loopFunc func(int, interface{})) {
	ele := ss.sl.GetElementByRank(start)
	for i := 0; i < step; i++ {
		if ele == nil {
			return
		}
		rank := start + i
		loopFunc(rank, ele.Value)
		ele = ele.Next()
	}
}

func (ss *SortedSet) Release() {
	for ID := range ss.member {
		delete(ss.member, ID)
	}
	ss.sl.Init()
}
