package bench

import (
	"testing"
)

// BenchmarkAppend는 슬라이스 append 성능을 측정합니다.
func BenchmarkAppend(b *testing.B) {
	
	b.ReportAllocs() // 할당 횟수와 바이트 보고
	b.SetBytes(8)    // 연산당 처리 바이트 (B/op 계산에 사용)

	for i := 0; i < b.N; i++ {
		s := make([]int, 0, 100)
		for j := 0; j < 100; j++ {
			s = append(s, j)
		}
		_ = s
	}
	
}