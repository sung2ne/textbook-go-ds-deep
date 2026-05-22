package main

import (
	"fmt"
	"runtime"
)

// 포인터 기반 — GC 부담 큼
type LinkedListNode struct {
	Value int
	Next  *LinkedListNode // 포인터마다 GC 추적
}

// 슬라이스 기반 — GC 부담 작음
type SliceStack struct {
	data []int // 포인터 하나 (슬라이스 헤더)
}

func gcStats() runtime.MemStats {
	var stats runtime.MemStats
	runtime.ReadMemStats(&stats)
	return stats
}

func main() {
	before := gcStats()

	// 연결 리스트로 100만 개 노드 생성
	head := &LinkedListNode{Value: 0}
	curr := head
	for i := 1; i < 1_000_000; i++ {
		curr.Next = &LinkedListNode{Value: i}
		curr = curr.Next
	}

	after := gcStats()
	fmt.Printf("GC 횟수: %d\n", after.NumGC-before.NumGC)
	fmt.Printf("힙 할당 총량: %d MB\n", (after.TotalAlloc-before.TotalAlloc)/1024/1024)

	_ = head
}