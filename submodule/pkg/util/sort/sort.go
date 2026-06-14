package sort

// can use in ASC sorted slice
func Search(n int, f func(int) bool) int {
	i, j := 0, n-1
	for i <= j {
		h := int(uint(i+j) >> 1)
		// i ≤ h < j
		if !f(h) {
			i = h + 1
		} else {
			j = h - 1
		}
	}
	// i == j
	return i
}
