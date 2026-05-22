package theory_vs_reality

import "testing"

func sliceContains(s []int, target int) bool {
	for _, v := range s {
		if v == target {
			return true
		}
	}
	return false
}

func mapContains(m map[int]struct{}, target int) bool {
	_, ok := m[target]
	return ok
}

func runBench(b *testing.B, n int) {
	data := make([]int, n)
	set := make(map[int]struct{}, n)
	for i := 0; i < n; i++ {
		data[i] = i
		set[i] = struct{}{}
	}
	target := n / 2 // 중간값 탐색

	b.Run("Slice", func(b *testing.B) {
		for b.Loop() {
			sliceContains(data, target)
		}
	})
	b.Run("Map", func(b *testing.B) {
		for b.Loop() {
			mapContains(set, target)
		}
	})
}

func BenchmarkN5(b *testing.B)      { runBench(b, 5) }
func BenchmarkN20(b *testing.B)     { runBench(b, 20) }
func BenchmarkN100(b *testing.B)    { runBench(b, 100) }
func BenchmarkN1000(b *testing.B)   { runBench(b, 1000) }
func BenchmarkN10000(b *testing.B)  { runBench(b, 10000) }