package lockfree

import (
	"sync"
	"testing"
)

type MutexStack[T any] struct {
	mu   sync.Mutex
	data []T
}

func (s *MutexStack[T]) Push(v T) {
	s.mu.Lock()
	s.data = append(s.data, v)
	s.mu.Unlock()
}

func (s *MutexStack[T]) Pop() (T, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if len(s.data) == 0 {
		var zero T
		return zero, false
	}
	v := s.data[len(s.data)-1]
	s.data = s.data[:len(s.data)-1]
	return v, true
}

func BenchmarkTreiberStack(b *testing.B) {
	s := &TreiberStack[int]{}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			s.Push(1)
			s.Pop()
		}
	})
}

func BenchmarkMutexStack(b *testing.B) {
	s := &MutexStack[int]{}
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			s.Push(1)
			s.Pop()
		}
	})
}