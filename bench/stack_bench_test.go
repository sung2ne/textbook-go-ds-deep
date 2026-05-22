package bench

import "testing"

func BenchmarkSliceStack(b *testing.B) {
	var s Stack[int]
	b.ResetTimer()
	for b.Loop() {
		for i := 0; i < 1000; i++ {
			s.Push(i)
		}
		for i := 0; i < 1000; i++ {
			s.Pop()
		}
	}
}