package main

import (
	"container/heap"
	"fmt"
	"pq"
)

func main() {
	h := &pq.IntHeap{5, 2, 4, 1, 3}
	heap.Init(h)

	heap.Push(h, 0)

	for h.Len() > 0 {
		fmt.Printf("%d ", heap.Pop(h))
	}
	// 0 1 2 3 4 5
}