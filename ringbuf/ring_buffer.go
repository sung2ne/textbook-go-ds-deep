package ringbuf

import "sync"

// RingBuffer는 고정 크기 순환 버퍼입니다.
type RingBuffer[T any] struct {
	buf    []T
	head   int // 다음 읽기 위치
	tail   int // 다음 쓰기 위치
	count  int // 현재 원소 수
	cap    int
	mu     sync.Mutex
}


// NewRingBuffer는 용량 cap의 Ring Buffer를 생성합니다.
func NewRingBuffer[T any](cap int) *RingBuffer[T] {
	return &RingBuffer[T]{
		buf: make([]T, cap),
		cap: cap,
	}
}

// Push는 원소를 추가합니다.
// 버퍼가 가득 찼으면 가장 오래된 원소를 덮어씁니다.
func (rb *RingBuffer[T]) Push(v T) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	rb.buf[rb.tail] = v
	rb.tail = (rb.tail + 1) % rb.cap

	if rb.count == rb.cap {
		// 가득 찼으면 head도 전진 (가장 오래된 것 제거)
		rb.head = (rb.head + 1) % rb.cap
	} else {
		rb.count++
	}
}

// Pop은 가장 오래된 원소를 꺼냅니다.
func (rb *RingBuffer[T]) Pop() (T, bool) {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if rb.count == 0 {
		var zero T
		return zero, false
	}

	v := rb.buf[rb.head]
	rb.head = (rb.head + 1) % rb.cap
	rb.count--
	return v, true
}

// Peek는 가장 최근 N개를 순서대로 반환합니다.
func (rb *RingBuffer[T]) Peek(n int) []T {
	rb.mu.Lock()
	defer rb.mu.Unlock()

	if n > rb.count {
		n = rb.count
	}
	result := make([]T, n)
	// head에서 시작해 n개 읽기
	start := rb.head
	for i := 0; i < n; i++ {
		result[i] = rb.buf[(start+i)%rb.cap]
	}
	return result
}

// Len은 현재 원소 수를 반환합니다.
func (rb *RingBuffer[T]) Len() int {
	rb.mu.Lock()
	defer rb.mu.Unlock()
	return rb.count
}