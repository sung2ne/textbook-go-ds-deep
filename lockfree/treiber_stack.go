package lockfree

import (
	"sync/atomic"
	"unsafe"
)

// node는 Treiber stack의 노드입니다.
type node struct {
	val  int
	next unsafe.Pointer // *node
}

// TreiberStack은 lock-free 스택입니다.
type TreiberStack struct {
	top unsafe.Pointer // *node
}


// Push는 값을 스택에 push합니다.
func (s *TreiberStack) Push(val int) {
	n := &node{val: val}
	for {
		oldTop := atomic.LoadPointer(&s.top)
		n.next = oldTop
		// CAS: top이 여전히 oldTop이면 n으로 교체
		if atomic.CompareAndSwapPointer(&s.top, oldTop, unsafe.Pointer(n)) {
			return
		}
		// 실패: 다른 goroutine이 먼저 push했음. 재시도
	}
}

// Pop은 스택에서 값을 pop합니다.
// 스택이 비어있으면 false를 반환합니다.
func (s *TreiberStack) Pop() (int, bool) {
	for {
		oldTop := atomic.LoadPointer(&s.top)
		if oldTop == nil {
			return 0, false
		}
		topNode := (*node)(oldTop)
		// CAS: top이 여전히 oldTop이면 top.next로 교체
		if atomic.CompareAndSwapPointer(&s.top, oldTop, topNode.next) {
			return topNode.val, true
		}
		// 실패: 다른 goroutine이 먼저 pop했음. 재시도
	}
}