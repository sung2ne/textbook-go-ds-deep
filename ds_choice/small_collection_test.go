package ds_choice

import (
	"testing"
)

const N = 16 // 이 크기 이하에서 슬라이스가 빠를 수 있음

func BenchmarkSliceLookup(b *testing.B) {
	s := make([]int, N)
	for i := range s {
		s[i] = i
	}
	target := N / 2
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		for _, v := range s {
			if v == target {
				break
			}
		}
	}
}

func BenchmarkMapLookup(b *testing.B) {
	m := make(map[int]bool, N)
	for i := 0; i < N; i++ {
		m[i] = true
	}
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_ = m[N/2]
	}
}