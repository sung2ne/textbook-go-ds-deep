package concurrent

import (
	"sync"
	"testing"
)

const producers = 4
const consumers = 4
const items = 10000

func BenchmarkChannel(b *testing.B) {
	for b.Loop() {
		q := NewChannelQueue[int](items * producers)
		var wg sync.WaitGroup
		for i := 0; i < producers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for j := 0; j < items; j++ {
					q.Enqueue(j)
				}
			}()
		}
		wg.Wait()
		for i := 0; i < producers*items; i++ {
			q.Dequeue()
		}
	}
}