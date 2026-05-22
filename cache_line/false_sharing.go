package cache_line

import (
	"sync"
	"testing"
)

// ❌ False Sharing 발생: 두 카운터가 같은 캐시 라인에 있음
type BadCounters struct {
	a int64 // 8B
	b int64 // 8B
	// a와 b는 같은 64B cache line에 있음!
}

// ✅ False Sharing 방지: padding으로 다른 캐시 라인에 배치
type GoodCounters struct {
	a   int64
	_   [56]byte // padding: 64B - 8B = 56B
	b   int64
	_   [56]byte
}

func BenchmarkFalseSharing(b *testing.B) {
	var c BadCounters
	var wg sync.WaitGroup

	
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wg.Add(2)
		// CPU0: a를 증가
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.a++
			}
		}()
		// CPU1: b를 증가 (a와 독립적이지만 같은 캐시 라인)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.b++
			}
		}()
		wg.Wait()
	}
	
}

func BenchmarkNoFalseSharing(b *testing.B) {
	var c GoodCounters
	var wg sync.WaitGroup

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		wg.Add(2)
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.a++
			}
		}()
		go func() {
			defer wg.Done()
			for j := 0; j < 1000; j++ {
				c.b++
			}
		}()
		wg.Wait()
	}
}