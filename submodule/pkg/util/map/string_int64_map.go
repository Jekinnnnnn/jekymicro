package _map

func StringInt64MapDiff(after map[string]int64, before map[string]int64) map[string]int64 {
	resMap := after
	for key, val := range before {
		resMap[key] -= val
	}
	return resMap
}

func StringInt64MapMerge(maps []map[string]int64) map[string]int64 {
	resMap := make(map[string]int64)
	if len(maps) == 0 {
		return resMap
	}
	for _, data := range maps {
		for key, val := range data {
			resMap[key] += val
		}
	}
	return resMap
}
