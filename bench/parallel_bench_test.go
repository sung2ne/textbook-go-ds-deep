package bench

import (
	"sync"
	"testing"
)

func BenchmarkMutexVsSyncMap(b *testing.B) {
	b.Run("mutex", func(b *testing.B) {
		var mu sync.Mutex
		m := make(map[int]int)
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				mu.Lock()
				m[1]++
				mu.Unlock()
			}
		})
	})

	b.Run("sync.Map", func(b *testing.B) {
		var sm sync.Map
		b.RunParallel(func(pb *testing.PB) {
			for pb.Next() {
				sm.Store(1, 1)
			}
		})
	})
}