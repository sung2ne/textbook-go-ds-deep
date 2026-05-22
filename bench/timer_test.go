package bench

import (
	"testing"
	"time"
)

func BenchmarkWithSetup(b *testing.B) {
	// 셋업 코드 — 측정에서 제외해야 함
	data := make([]int, 100_000)
	for i := range data {
		data[i] = i
	}

	b.ResetTimer() // 여기까지의 시간을 측정에서 제외

	for b.Loop() {
		_ = sum(data)
	}
}

func BenchmarkWithTeardown(b *testing.B) {
	for b.Loop() {
		b.StopTimer()
		// 매 반복마다 필요한 셋업
		data := make([]int, 100)
		for i := range data {
			data[i] = i
		}
		b.StartTimer()

		_ = sum(data)
	}
}

// 나쁜 예 — 셋업을 측정에 포함
func BenchmarkBad(b *testing.B) {
	for b.Loop() {
		data := make([]int, 100) // 이 할당도 측정에 포함됨!
		for i := range data {
			data[i] = i
		}
		_ = sum(data)
	}
}

func init() {
	_ = time.Now() // 컴파일러 임포트 에러 방지
}