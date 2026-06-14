package _map

func StringStringInt64MapDiff(after map[string]map[string]int64, before map[string]map[string]int64) map[string]map[string]int64 {
	resMap := make(map[string]map[string]int64)
	for k, vMap := range after {
		for key, val := range vMap {
			resMap[k] = make(map[string]int64)
			resMap[k][key] = val
		}
	}
	for k, vMap := range before {
		for key, val := range vMap {
			if resMap[k] == nil {
				resMap[k] = make(map[string]int64)
			}
			resMap[k][key] -= val
		}
	}
	return resMap
}

func StringStringInt64MapMerge(maps []map[string]map[string]int64) map[string]map[string]int64 {
	resMap := make(map[string]map[string]int64)
	if len(maps) == 0 {
		return resMap
	}
	for _, data := range maps {
		for k, vMap := range data {
			for key, val := range vMap {
				if resMap[k] == nil {
					resMap[k] = make(map[string]int64)
				}
				resMap[k][key] += val
			}
		}

	}
	return resMap
}

func StringStringInt64MapFilter(before map[string]map[string]int64, filter []string) map[string]map[string]int64 {
	resMap := make(map[string]map[string]int64)
	if len(before) == 0 || len(filter) == 0 {
		return resMap
	}
	for _, key := range filter {
		if val, ok := before[key]; ok {
			resMap[key] = val
		}
	}
	return resMap
}
