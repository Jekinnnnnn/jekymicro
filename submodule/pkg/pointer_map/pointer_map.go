package pointer_map

const (
	SHRINK_SIZE = 32
)

type MapObj struct {
	Key string
	Val interface{}
}

type PMap struct {
	objSlice []MapObj
	idxMap   map[string]int
	tail     int
}

func NewPointerMap() *PMap {
	return &PMap{
		objSlice: make([]MapObj, 0),
		idxMap:   make(map[string]int),
		tail:     0,
	}
}

func (pMap *PMap) Len() int {
	return pMap.tail
}

func (pMap *PMap) Get(key string) (interface{}, bool) {
	if idx, ok := pMap.idxMap[key]; ok {
		return pMap.objSlice[idx].Val, true
	}
	return nil, false
}

func (pMap *PMap) Set(key string, val interface{}) {
	if idx, exist := pMap.idxMap[key]; exist {
		pMap.objSlice[idx].Val = val
		return
	}

	pMap.idxMap[key] = pMap.tail
	newObj := MapObj{
		Key: key,
		Val: val,
	}
	if pMap.tail < len(pMap.objSlice) {
		pMap.objSlice[pMap.tail] = newObj
	} else {
		pMap.objSlice = append(pMap.objSlice, newObj)
	}
	pMap.tail++
}

func (pMap *PMap) Del(key string) {
	if curIdx, ok := pMap.idxMap[key]; ok {
		delete(pMap.idxMap, key)
		if curIdx == pMap.tail-1 {
			pMap.objSlice[curIdx] = MapObj{}
			pMap.tail--
		} else {
			// swap cur and last
			pMap.tail--
			lastObj := pMap.objSlice[pMap.tail]
			pMap.objSlice[curIdx] = lastObj
			pMap.idxMap[lastObj.Key] = curIdx
			pMap.objSlice[pMap.tail] = MapObj{}
		}
	} else {
		return
	}

	if pMap.tail > SHRINK_SIZE && (float32(pMap.tail)/float32(len(pMap.objSlice)) < 0.4) {
		pMap.shrink()
	}
}

func (pMap *PMap) shrink() {
	if pMap.tail < len(pMap.objSlice) {
		pMap.objSlice = pMap.objSlice[0:pMap.tail]
	}
}

// read only
func (pMap *PMap) ForEach(f func(obj MapObj)) {
	for _, idx := range pMap.idxMap {
		obj := pMap.objSlice[idx]
		f(obj)
	}
}

func (pMap *PMap) ForEachValue(f func(interface{})) {
	for _, idx := range pMap.idxMap {
		obj := pMap.objSlice[idx]
		f(obj.Val)
	}
}

// if want to delete key function should return nil
func (pMap *PMap) ForEachModifyValue(f func(obj MapObj) interface{}) {
	for key, idx := range pMap.idxMap {
		obj := pMap.objSlice[idx]
		newVal := f(obj)
		if newVal == nil {
			pMap.Del(key)
		} else {
			pMap.objSlice[idx].Val = newVal
		}
	}
}

func (pMap *PMap) Clear() {
	pMap.objSlice = pMap.objSlice[:0]
	for key := range pMap.idxMap {
		delete(pMap.idxMap, key)
	}
	pMap.tail = 0
}
