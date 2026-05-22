package sync_pkg

import (
	"fmt"
	"sync"
)

// SafeCounter는 mutex로 보호된 카운터입니다.
type SafeCounter struct {
	mu sync.Mutex
	v  map[string]int
}


// Inc는 키의 카운터를 1 증가시킵니다.
func (c *SafeCounter) Inc(key string) {
	c.mu.Lock()
	c.v[key]++
	c.mu.Unlock()
}

// Value는 키의 카운터 값을 반환합니다.
func (c *SafeCounter) Value(key string) int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.v[key]
}


func MutexDemo() {
	c := SafeCounter{v: make(map[string]int)}
	var wg sync.WaitGroup

	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			c.Inc("somekey")
		}()
	}

	wg.Wait()
	fmt.Println(c.Value("somekey")) // 항상 1000
}