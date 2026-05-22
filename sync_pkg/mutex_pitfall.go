package sync_pkg

import "sync"

type BadCounter struct {
	mu sync.Mutex // ❌ 구조체를 복사하면 뮤텍스도 복사됨
	n  int
}

type GoodCounter struct {
	mu *sync.Mutex // ✅ 포인터로 공유
	n  int
}

// ❌ 뮤텍스가 복사되어 의미 없음
func badIncrement(c BadCounter) {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

// ✅ 같은 뮤텍스 사용
func goodIncrement(c *GoodCounter) {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}