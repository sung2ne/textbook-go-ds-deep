package cache_line

import (
	"runtime"
	"sync/atomic"
	"unsafe"
)

const cacheLineSize = 64

// paddedInt64는 cache line padding이 있는 int64입니다.
type paddedInt64 struct {
	v   int64
	_   [cacheLineSize - unsafe.Sizeof(int64(0))]byte
}

// ShardedCounter는 CPU 코어별로 분리된 카운터입니다.
type ShardedCounter struct {
	shards []paddedInt64
}


// NewShardedCounter는 코어 수만큼 샤드를 가진 카운터를 생성합니다.
func NewShardedCounter() *ShardedCounter {
	return &ShardedCounter{
		shards: make([]paddedInt64, runtime.GOMAXPROCS(0)),
	}
}

// Inc는 카운터를 증가시킵니다.
// 현재 P(logical processor) 번호를 샤드 인덱스로 사용합니다.
func (c *ShardedCounter) Inc() {
	// goroutine을 현재 P에 고정 (정확하지 않지만 근사치로 사용)
	idx := int(atomic.LoadUint64((*uint64)(unsafe.Pointer(&struct{}{}))) >> 3)
	idx = idx % len(c.shards)
	atomic.AddInt64(&c.shards[idx].v, 1)
}

// Value는 모든 샤드의 합계를 반환합니다.
func (c *ShardedCounter) Value() int64 {
	var total int64
	for i := range c.shards {
		total += atomic.LoadInt64(&c.shards[i].v)
	}
	return total
}