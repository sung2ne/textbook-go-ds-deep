package patterns

// 나쁜 예 — 매번 재할당
func filterBad(items []int, keep func(int) bool) []int {
	var result []int
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}

// 좋은 예 — 최대 크기로 미리 할당
func filterGood(items []int, keep func(int) bool) []int {
	result := make([]int, 0, len(items)) // 최대 len(items)개
	for _, item := range items {
		if keep(item) {
			result = append(result, item)
		}
	}
	return result
}