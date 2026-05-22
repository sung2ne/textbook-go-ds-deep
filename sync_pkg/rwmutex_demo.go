package sync_pkg

import (
	"sync"
)

// RWCache는 RWMutex로 보호된 캐시입니다.
type RWCache struct {
	mu    sync.RWMutex
	cache map[string]string
}


// Get은 읽기 락을 사용합니다. 동시에 여러 goroutine이 읽을 수 있습니다.
func (c *RWCache) Get(key string) (string, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	v, ok := c.cache[key]
	return v, ok
}

// Set은 쓰기 락을 사용합니다. 독점 접근입니다.
func (c *RWCache) Set(key, value string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache[key] = value
}