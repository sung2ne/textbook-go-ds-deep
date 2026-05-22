package dispatch

import "testing"

type Adder interface {
	Add(a, b int) int
}

type DirectAdder struct{}
func (DirectAdder) Add(a, b int) int { return a + b }

func addDirect(a, b int) int { return a + b }

func BenchmarkDirectCall(b *testing.B) {
	for b.Loop() {
		addDirect(3, 4)
	}
}

func BenchmarkInterfaceCall(b *testing.B) {
	var adder Adder = DirectAdder{}
	for b.Loop() {
		adder.Add(3, 4)
	}
}