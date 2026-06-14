package math

import (
	"errors"
	"fmt"
	"math/rand"

	"golang.org/x/exp/constraints"
)

func RandomSignedInt[T constraints.Integer](min, max T) (T, error) {
	if min > max {
		return 0, errors.New("invalid range: min must be less than max")
	}
	rangeSize := max - min + 1
	if int64(rangeSize) > int64(^uint(0)>>1) {
		return 0, errors.New("range size overflow: cannot safely use rand.Intn")
	}
	// 使用rand.Intn生成随机数
	return T(rand.Intn(int(rangeSize))) + min, nil
}

func RandomSliceSelection[T constraints.Integer](selectCnt, sliceLen T) ([]T, error) {
	if selectCnt > sliceLen {
		return nil, fmt.Errorf("invalid input: selectCnt=%d must be less than sliceLen=%d", selectCnt, sliceLen)
	}

	indexList := make([]T, sliceLen)
	for i := range indexList {
		indexList[i] = T(i)
	}

	rand.Shuffle(int(sliceLen), func(i, j int) {
		indexList[i], indexList[j] = indexList[j], indexList[i]
	})

	return indexList[:selectCnt], nil
}

func RandomSliceRepeatingSelection[T constraints.Integer](selectCnt, sliceLen T) ([]T, error) {
	indexList := make([]T, sliceLen)
	for i := range indexList {
		indexList[i] = T(i)
	}

	result := make([]T, 0, int(selectCnt))
	for i := 0; i < int(selectCnt); i++ {
		rand.Shuffle(int(sliceLen), func(i, j int) {
			indexList[i], indexList[j] = indexList[j], indexList[i]
		})
		result = append(result, indexList[0])
	}

	return result, nil
}

func Min[T constraints.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

func Max[T constraints.Ordered](a, b T) T {
	if a > b {
		return a
	}
	return b
}

// targetRate: 目标概率值（命中阈值）
// maxRange: 随机数生成的最大范围（1到maxRange的闭区间）
func IsHit[T constraints.Integer](targetRate, maxRange T) bool {
	if targetRate <= 0 || maxRange <= 0 || targetRate > maxRange {
		return false
	}
	randNum := T(rand.Int63n(int64(maxRange)) + 1)
	return randNum <= targetRate
}
