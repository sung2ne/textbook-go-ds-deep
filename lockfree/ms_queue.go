package lockfree

import (
	"sync/atomic"
	"unsafe"
)

// msNode는 Michael-Scott 큐의 노드입니다.
type msNode struct {
	val  int
	next unsafe.Pointer
}

// MSQueue는 lock-free FIFO 큐입니다.
// Michael-Scott 알고리즘을 사용합니다.
type MSQueue struct {
	head unsafe.Pointer // dummy node
	tail unsafe.Pointer
}


// NewMSQueue는 빈 Michael-Scott 큐를 생성합니다.
func NewMSQueue() *MSQueue {
	dummy := &msNode{}
	p := unsafe.Pointer(dummy)
	return &MSQueue{head: p, tail: p}
}

// Enqueue는 값을 큐에 추가합니다.
func (q *MSQueue) Enqueue(val int) {
	n := &msNode{val: val}
	for {
		tail := atomic.LoadPointer(&q.tail)
		tailNode := (*msNode)(tail)
		next := atomic.LoadPointer(&tailNode.next)

		if tail == atomic.LoadPointer(&q.tail) { // tail이 변경되지 않았는지 확인
			if next == nil {
				// tail이 실제 마지막 노드
				if atomic.CompareAndSwapPointer(&tailNode.next, nil, unsafe.Pointer(n)) {
					// tail 포인터를 새 노드로 전진 (실패해도 다른 goroutine이 해줌)
					atomic.CompareAndSwapPointer(&q.tail, tail, unsafe.Pointer(n))
					return
				}
			} else {
				// tail이 뒤처져 있음: 다른 goroutine이 enqueue 중
				// tail을 전진시켜 도움
				atomic.CompareAndSwapPointer(&q.tail, tail, next)
			}
		}
	}
}

// Dequeue는 큐에서 값을 꺼냅니다.
func (q *MSQueue) Dequeue() (int, bool) {
	for {
		head := atomic.LoadPointer(&q.head)
		tail := atomic.LoadPointer(&q.tail)
		headNode := (*msNode)(head)
		next := atomic.LoadPointer(&headNode.next)

		if head == atomic.LoadPointer(&q.head) {
			if head == tail {
				if next == nil {
					return 0, false // 큐가 비어있음
				}
				// tail이 뒤처진 상태: 전진시킴
				atomic.CompareAndSwapPointer(&q.tail, tail, next)
			} else {
				nextNode := (*msNode)(next)
				val := nextNode.val
				if atomic.CompareAndSwapPointer(&q.head, head, next) {
					return val, true
				}
			}
		}
	}
}