package bench

import (
	"testing"
	"sort"
)

func BenchmarkSort(b *testing.B) {
	
	for i := 0; i < b.N; i++ {
		// 데이터 준비 (측정 제외)
		b.StopTimer()
		data := make([]int, 10000)
		for j := range data {
			data[j] = 10000 - j
		}
		b.StartTimer()

		// 측정 대상
		sort.Ints(data)
	}
	
}