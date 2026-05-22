package complexity

import "testing"

// 선형 탐색 — O(n) but 캐시 친화적
func linearSearch(data []int, target int) bool {
	for _, v := range data {
		if v == target {
			return true
		}
	}
	return false
}

// map 조회 — O(1) average but 오버헤드 있음
func mapContains(set map[int]struct{}, target int) bool {
	_, ok := set[target]
	return ok
}

func BenchmarkSmallN(b *testing.B) {
	n := 10 // 작은 n
	data := make([]int, n)
	set := make(map[int]struct{}, n)
	for i := 0; i < n; i++ {
		data[i] = i
		set[i] = struct{}{}
	}
	target := n / 2

	b.Run("Slice", func(b *testing.B) {
		for b.Loop() {
			linearSearch(data, target)
		}
	})

	b.Run("Map", func(b *testing.B) {
		for b.Loop() {
			mapContains(set, target)
		}
	})
}