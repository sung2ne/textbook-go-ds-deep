package cache

import "testing"

const N = 100_000

// 슬라이스 순회 — 연속 메모리, 캐시 친화적
func sumSlice(data []int) int {
	total := 0
	for _, v := range data {
		total += v
	}
	return total
}

// 연결 리스트 순회 — 포인터 추적, 캐시 비친화적
type Node struct {
	Value int
	Next  *Node
}

func sumList(head *Node) int {
	total := 0
	for n := head; n != nil; n = n.Next {
		total += n.Value
	}
	return total
}

func BenchmarkSliceSum(b *testing.B) {
	data := make([]int, N)
	for i := range data {
		data[i] = i
	}
	b.ResetTimer()
	for b.Loop() {
		sumSlice(data)
	}
}

func BenchmarkListSum(b *testing.B) {
	// 연결 리스트 구성
	head := &Node{Value: 0}
	curr := head
	for i := 1; i < N; i++ {
		curr.Next = &Node{Value: i}
		curr = curr.Next
	}
	b.ResetTimer()
	for b.Loop() {
		sumList(head)
	}
}