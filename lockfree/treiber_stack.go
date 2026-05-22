package lockfree

import (
	"sync/atomic"
)

type stackNode[T any] struct {
	value T
	next  *stackNode[T]
}

// TreiberStack은 Lock-Free 스택입니다
type TreiberStack[T any] struct {
	head atomic.Pointer[stackNode[T]]
}

// Push는 스택에 값을 추가합니다 — Lock-Free
func (s *TreiberStack[T]) Push(value T) {
	node := &stackNode[T]{value: value}
	for {
		old := s.head.Load()
		node.next = old
		// CAS: head가 여전히 old이면 node로 교체
		if s.head.CompareAndSwap(old, node) {
			return
		}
		// 실패 시 재시도 (다른 goroutine이 먼저 변경)
	}
}

// Pop은 스택에서 값을 꺼냅니다 — Lock-Free
func (s *TreiberStack[T]) Pop() (T, bool) {
	for {
		old := s.head.Load()
		if old == nil {
			var zero T
			return zero, false
		}
		// CAS: head가 여전히 old이면 old.next로 교체
		if s.head.CompareAndSwap(old, old.next) {
			return old.value, true
		}
		// 실패 시 재시도
	}
}