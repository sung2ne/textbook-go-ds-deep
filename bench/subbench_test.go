package bench

import (
	"fmt"
	"testing"
)

// BenchmarkMapVsSlice는 맵과 슬라이스 조회를 크기별로 비교합니다.
func BenchmarkMapVsSlice(b *testing.B) {
	sizes := []int{10, 100, 1000, 10000}

	
	for _, size := range sizes {
		b.Run(fmt.Sprintf("slice/%d", size), func(b *testing.B) {
			s := make([]int, size)
			for i := range s {
				s[i] = i
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// 중간 원소 선형 탐색
				target := size / 2
				for _, v := range s {
					if v == target {
						break
					}
				}
			}
		})

		b.Run(fmt.Sprintf("map/%d", size), func(b *testing.B) {
			m := make(map[int]bool, size)
			for i := 0; i < size; i++ {
				m[i] = true
			}
			b.ResetTimer()
			for i := 0; i < b.N; i++ {
				// 해시맵 조회 O(1)
				_ = m[size/2]
			}
		})
	}
	
}