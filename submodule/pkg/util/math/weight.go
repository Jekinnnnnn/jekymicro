package math

import (
	"math/rand"

	"golang.org/x/exp/constraints"
)

type RandomElement[T constraints.Integer] struct {
	Weight T
	Idx    int
	Used   bool
}

func WeightedNonRepeatingRandomAsMuchAsPossible[T constraints.Integer](weightList []T, drawCnt int) ([]int, bool) {
	if len(weightList) == 0 || drawCnt <= 0 {
		return nil, false
	}
	randomList := make([]RandomElement[T], len(weightList))
	for i, weight := range weightList {
		randomList[i] = RandomElement[T]{
			Weight: weight,
			Idx:    i,
			Used:   false,
		}
	}
	result := make([]int, 0, drawCnt)
	for i := 0; i < drawCnt; i++ {
		var totalWeight T
		validEle := false
		for _, ele := range randomList {
			if ele.Used {
				continue
			}
			totalWeight += ele.Weight
			validEle = true
		}
		if !validEle {
			break
		}
		randomWeight := rand.Int63n(int64(totalWeight))
		var currentWeight T
		selected := false
		for j := range randomList {
			if randomList[j].Used {
				continue
			}
			currentWeight += randomList[j].Weight
			if T(randomWeight) < currentWeight {
				randomList[j].Used = true
				result = append(result, randomList[j].Idx)
				selected = true
				break
			}
		}
		if !selected {
			break
		}
	}
	return result, len(result) == drawCnt
}

func WeightedNonRepeatingRandom[T constraints.Integer](weightList []T, drawCnt int) ([]int, bool) {
	if len(weightList) == 0 || drawCnt <= 0 {
		return nil, false
	}
	randomList := make([]RandomElement[T], len(weightList))
	for i, weight := range weightList {
		randomList[i] = RandomElement[T]{
			Weight: weight,
			Idx:    i,
			Used:   false,
		}
	}
	result := make([]int, 0, drawCnt)
	availableEle := len(randomList)
	if drawCnt > availableEle {
		return nil, false
	}

	for i := 0; i < drawCnt; i++ {
		var totalWeight T
		validEle := false
		for _, ele := range randomList {
			if ele.Used {
				continue
			}
			totalWeight += ele.Weight
			validEle = true
		}
		if !validEle {
			break
		}
		randomWeight := rand.Int63n(int64(totalWeight))
		var currentWeight T
		selected := false
		for j := range randomList {
			if randomList[j].Used {
				continue
			}
			currentWeight += randomList[j].Weight
			if T(randomWeight) < currentWeight {
				randomList[j].Used = true
				result = append(result, randomList[j].Idx)
				selected = true
				break
			}
		}
		if !selected {
			break
		}
	}
	return result, len(result) == drawCnt
}

func WeightedRepeatingRandom[T constraints.Integer](weightList []T, drawCnt int) ([]int, bool) {
	if len(weightList) == 0 || drawCnt <= 0 {
		return nil, false
	}
	randomList := make([]RandomElement[T], len(weightList))
	for i, weight := range weightList {
		randomList[i] = RandomElement[T]{
			Weight: weight,
			Idx:    i,
		}
	}
	result := make([]int, 0, drawCnt)
	var totalWeight T
	for _, ele := range randomList {
		totalWeight += ele.Weight
	}
	for i := 0; i < drawCnt; i++ {
		randomWeight := rand.Int63n(int64(totalWeight))
		var currentWeight T
		selected := false
		for j := range randomList {
			currentWeight += randomList[j].Weight
			if T(randomWeight) < currentWeight {
				result = append(result, randomList[j].Idx)
				selected = true
				break
			}
		}
		if !selected {
			break
		}
	}
	return result, len(result) == drawCnt
}

/*
type Ball struct {
	Color  string
	Weight int
	Count  int
}

func NewBallPool() []int {
	raw := []Ball{
		{Color: "白色", Weight: 0, Count: 27},
		{Color: "绿色", Weight: 20, Count: 27},
		{Color: "蓝色", Weight: 40, Count: 27},
		{Color: "紫色", Weight: 21, Count: 27},
		{Color: "橙色", Weight: 10, Count: 27},
		{Color: "金色", Weight: 5, Count: 27},
	}
	weights := make([]int, 0)
	for _, ball := range raw {
		for i := 0; i < ball.Count; i++ {
			weights = append(weights, ball.Weight)
		}
	}
	rand.Shuffle(len(weights), func(i, j int) {
		weights[i], weights[j] = weights[j], weights[i]
	})
	return weights
}

func ValidateDrawing(iterations, drawCnt int) map[int]float64 {
	// key是权重值，value是被抽中的概率
	results := make(map[int]float64)
	weights := []int{5, 0, 10, 20, 21, 40} // 所有可能的权重值
	for _, w := range weights {
		results[w] = 0
	}

	totalDraws := 0

	weightList := NewBallPool()
	for i := 0; i < iterations; i++ {
		if indices, ok := WeightedNonRepeatingRandom(weightList, drawCnt); ok {
			totalDraws += drawCnt
			// 统计每个权重出现的次数
			for _, idx := range indices {
				weight := weightList[idx]
				results[weight]++
			}
		}
	}

	// 计算概率
	for weight := range results {
		results[weight] = results[weight] / float64(totalDraws)
	}

	return results
}

func main() {
	iterations := 20000
	drawCnt := 3
	results := ValidateDrawing(iterations, drawCnt)
	// 权重到颜色的映射
	weightToColor := map[int]string{
		5:  "金色",
		0: "白色",
		10: "橙色",
		21: "紫色",
		20: "绿色",
		40: "蓝色",
	}

	fmt.Printf("\n经过%d次实验（每次抽取%d个球）的统计结果：\n", iterations, drawCnt)
	for weight, prob := range results {
		color := weightToColor[weight]
		fmt.Printf("权重%d(%s)球被抽中的概率为: %.4f%%\n", weight, color, prob*100)
	}
}
*/
