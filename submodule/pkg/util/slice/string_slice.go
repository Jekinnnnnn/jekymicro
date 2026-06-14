package slice

import (
	"math/rand"
	"time"
)

func StringSliceUnique(s []string) []string {
	ret := make([]string, 0)
	if len(s) == 0 {
		return ret
	}
	m := make(map[string]bool)
	for _, v := range s {
		m[v] = true
	}
	for v, _ := range m {
		ret = append(ret, v)
	}
	return ret
}

func StringInSlice(str string, strs []string) bool {
	for _, s := range strs {
		if s == str {
			return true
		}
	}
	return false
}

func StringSliceShuffle(slice []string) []string {
	n := len(slice)
	for i := 0; i < n; i++ {
		rd := rand.New(rand.NewSource(time.Now().UnixNano()))
		idx := rd.Intn(n)
		slice[idx], slice[n-1] = slice[n-1], slice[idx]
	}
	return slice
}
