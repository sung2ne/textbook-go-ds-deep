package prealloc

import "testing"

// 재할당 발생 — 매번 용량이 부족해서 새 배열을 만듦
func buildWithoutPrealloc(n int) []int {
	var s []int
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

// 사전 할당 — 재할당 없음
func buildWithPrealloc(n int) []int {
	s := make([]int, 0, n) // 용량을 n으로 미리 설정
	for i := 0; i < n; i++ {
		s = append(s, i)
	}
	return s
}

func BenchmarkWithoutPrealloc(b *testing.B) {
	for b.Loop() {
		_ = buildWithoutPrealloc(10_000)
	}
}

func BenchmarkWithPrealloc(b *testing.B) {
	for b.Loop() {
		_ = buildWithPrealloc(10_000)
	}
}