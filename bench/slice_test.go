package bench

import "testing"

func sum(data []int) int {
	total := 0
	for _, v := range data {
		total += v
	}
	return total
}

// BenchmarkSum은 sum 함수의 성능을 측정합니다
func BenchmarkSum(b *testing.B) {
	data := make([]int, 1000)
	for i := range data {
		data[i] = i
	}

	b.ResetTimer() // 셋업 시간을 측정에서 제외

	for b.Loop() { // Go 1.24+, 이전 버전은 for i := 0; i < b.N; i++
		sum(data)
	}
}