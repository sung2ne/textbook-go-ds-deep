package ds_choice

import "testing"

func BenchmarkSliceWithoutPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := []int{} // 초기 용량 없음
		for j := 0; j < 10000; j++ {
			s = append(s, j)
		}
		_ = s
	}
}

func BenchmarkSliceWithPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 10000) // 미리 10000 용량 확보
		for j := 0; j < 10000; j++ {
			s = append(s, j)
		}
		_ = s
	}
}

func BenchmarkMapWithoutPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		m := make(map[int]int)
		for j := 0; j < 10000; j++ {
			m[j] = j
		}
		_ = m
	}
}

func BenchmarkMapWithPrealloc(b *testing.B) {
	for i := 0; i < b.N; i++ {
		m := make(map[int]int, 10000) // 힌트 제공
		for j := 0; j < 10000; j++ {
			m[j] = j
		}
		_ = m
	}
}