package times

func GetPercentageByExtra(extra int64) uint64 {
	//total rate
	rate := 100 + extra

	// fix to positive number
	if rate < 0 {
		rate = 0
	}
	return uint64(rate)
}

func GetPermillageByExtra(extra int64) uint64 {
	//total rate
	rate := 1000 + extra

	// fix to positive number
	if rate < 0 {
		rate = 0
	}
	return uint64(rate)
}

func Uint64TimesByPercentage(number uint64, rate uint64) uint64 {
	return number * rate / 100 //calculate with 100%
}

func Uint64TimesByPermillage(number uint64, rate uint64) uint64 {
	return number * rate / 1000 //calculate with 1000‰
}

func Uint64TimesByExtraPercentage(number uint64, extra int64) uint64 {
	rate := GetPercentageByExtra(extra)
	return Uint64TimesByPercentage(number, rate)
}

func Uint64TimesByExtraPermillage(number uint64, extra int64) uint64 {
	rate := GetPermillageByExtra(extra)
	return Uint64TimesByPermillage(number, rate)
}
