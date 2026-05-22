package concurrent

import "sync/atomic"

type msNode[T any] struct {
	value T
	next  atomic.Pointer[msNode[T]]
}

// MSQueue는 Michael-Scott Lock-Free 큐입니다
type MSQueue[T any] struct {
	head atomic.Pointer[msNode[T]] // dequeue 쪽
	tail atomic.Pointer[msNode[T]] // enqueue 쪽
}

func NewMSQueue[T any]() *MSQueue[T] {
	dummy := &msNode[T]{} // sentinel 노드
	q := &MSQueue[T]{}
	q.head.Store(dummy)
	q.tail.Store(dummy)
	return q
}

func (q *MSQueue[T]) Enqueue(value T) {
	node := &msNode[T]{value: value}
	for {
		tail := q.tail.Load()
		next := tail.next.Load()
		if tail == q.tail.Load() { // tail이 여전히 유효한지 확인
			if next == nil {
				// tail의 next를 새 노드로 설정
				if tail.next.CompareAndSwap(nil, node) {
					// tail을 새 노드로 이동 (실패해도 다음 Enqueue가 처리)
					q.tail.CompareAndSwap(tail, node)
					return
				}
			} else {
				// tail이 뒤처져 있음 — 앞으로 이동
				q.tail.CompareAndSwap(tail, next)
			}
		}
	}
}

func (q *MSQueue[T]) Dequeue() (T, bool) {
	for {
		head := q.head.Load()
		tail := q.tail.Load()
		next := head.next.Load()
		if head == q.head.Load() {
			if head == tail {
				if next == nil {
					var zero T
					return zero, false // 비어있음
				}
				// tail이 뒤처짐 — 이동
				q.tail.CompareAndSwap(tail, next)
			} else {
				value := next.value
				if q.head.CompareAndSwap(head, next) {
					return value, true
				}
			}
		}
	}
}