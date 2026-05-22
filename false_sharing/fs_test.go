package false_sharing

import (
	"sync"
	"testing"
)

// false sharing 발생 — 두 카운터가 같은 캐시 라인에 있을 수 있음
type CounterPair struct {
	A int64
	B int64
}

// padding으로 false sharing 방지
type CounterPadded struct {
	A   int64
	_   [56]byte // 패딩: A가 캐시 라인 하나를 독점
	B   int64
	_   [56]byte
}

func BenchmarkCounterPair(b *testing.B) {
	var pair CounterPair
	var wg sync.WaitGroup
	b.ResetTimer()
	for b.Loop() {
		wg.Add(2)
		go func() { defer wg.Done(); pair.A++ }()
		go func() { defer wg.Done(); pair.B++ }()
		wg.Wait()
	}
}

func BenchmarkCounterPadded(b *testing.B) {
	var pair CounterPadded
	var wg sync.WaitGroup
	b.ResetTimer()
	for b.Loop() {
		wg.Add(2)
		go func() { defer wg.Done(); pair.A++ }()
		go func() { defer wg.Done(); pair.B++ }()
		wg.Wait()
	}
}