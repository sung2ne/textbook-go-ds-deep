package bench

import "testing"

// 매번 새 슬라이스 할당
func buildSliceNew(n int) []int {
	s := make([]int, n) // 힙 할당 발생
	for i := range s {
		s[i] = i
	}
	return s
}

// 미리 할당된 슬라이스 재사용
func buildSliceReuse(dst []int) []int {
	dst = dst[:0] // 길이만 0으로, 메모리는 유지
	for i := 0; i < cap(dst); i++ {
		dst = append(dst, i)
	}
	return dst
}

func BenchmarkBuildSliceNew(b *testing.B) {
	for b.Loop() {
		_ = buildSliceNew(100)
	}
}

func BenchmarkBuildSliceReuse(b *testing.B) {
	buf := make([]int, 0, 100) // 한 번만 할당
	for b.Loop() {
		buf = buildSliceReuse(buf)
	}
}