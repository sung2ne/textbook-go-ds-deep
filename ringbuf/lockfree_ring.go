package ringbuf

import (
	"runtime"
	"sync/atomic"
)

// LockFreeRingBuffer는 SPSC lock-free Ring Buffer입니다.
// 생산자와 소비자가 각각 하나일 때만 안전합니다.
type LockFreeRingBuffer struct {
	buf  []int
	head uint64 // 소비자만 씀
	_    [56]byte // padding (false sharing 방지)
	tail uint64 // 생산자만 씀
	cap  uint64
}


// NewLockFreeRingBuffer는 용량 cap의 lock-free Ring Buffer를 생성합니다.
// cap은 2의 거듭제곱이어야 합니다 (& 연산 최적화).
func NewLockFreeRingBuffer(cap uint64) *LockFreeRingBuffer {
	return &LockFreeRingBuffer{
		buf: make([]int, cap),
		cap: cap,
	}
}

// Enqueue는 값을 추가합니다. 버퍼가 가득 차면 false를 반환합니다.
func (rb *LockFreeRingBuffer) Enqueue(v int) bool {
	tail := atomic.LoadUint64(&rb.tail)
	head := atomic.LoadUint64(&rb.head)

	if tail-head >= rb.cap {
		return false // 가득 참
	}

	rb.buf[tail&(rb.cap-1)] = v
	atomic.StoreUint64(&rb.tail, tail+1)
	return true
}

// Dequeue는 값을 꺼냅니다. 비어있으면 false를 반환합니다.
func (rb *LockFreeRingBuffer) Dequeue() (int, bool) {
	head := atomic.LoadUint64(&rb.head)
	tail := atomic.LoadUint64(&rb.tail)

	if head >= tail {
		return 0, false // 비어있음
	}

	v := rb.buf[head&(rb.cap-1)]
	atomic.StoreUint64(&rb.head, head+1)
	return v, true
}

// Yield는 CPU를 양보합니다 (busy-wait 시 사용).
func Yield() {
	runtime.Gosched()
}