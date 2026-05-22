package queue

// RingQueue는 원형 버퍼 기반 큐입니다
type RingQueue[T any] struct {
	buf   []T
	head  int // 다음 Dequeue 위치
	tail  int // 다음 Enqueue 위치
	count int
}

func NewRingQueue[T any](cap int) *RingQueue[T] {
	return &RingQueue[T]{buf: make([]T, cap)}
}

func (q *RingQueue[T]) Enqueue(item T) {
	if q.count == len(q.buf) {
		q.grow()
	}
	q.buf[q.tail] = item
	q.tail = (q.tail + 1) % len(q.buf)
	q.count++
}

func (q *RingQueue[T]) Dequeue() (T, bool) {
	if q.count == 0 {
		var zero T
		return zero, false
	}
	item := q.buf[q.head]
	q.buf[q.head] = *new(T) // GC
	q.head = (q.head + 1) % len(q.buf)
	q.count--
	return item, true
}

func (q *RingQueue[T]) grow() {
	newCap := len(q.buf) * 2
	if newCap == 0 {
		newCap = 4
	}
	newBuf := make([]T, newCap)
	// head부터 순서대로 새 버퍼에 복사
	n := copy(newBuf, q.buf[q.head:])
	copy(newBuf[n:], q.buf[:q.head])
	q.buf = newBuf
	q.head = 0
	q.tail = q.count
}