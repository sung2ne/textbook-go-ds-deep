package main

import (
	"fmt"
	"runtime"
)

func main() {
	m := make(map[int]int)
	var stats1, stats2 runtime.MemStats

	runtime.ReadMemStats(&stats1)

	// 점진적으로 원소 추가 — 어느 시점에 확장 발생
	for i := 0; i < 10_000; i++ {
		m[i] = i * 2
	}

	runtime.ReadMemStats(&stats2)
	fmt.Printf("힙 할당: %d KB\n", (stats2.TotalAlloc-stats1.TotalAlloc)/1024)
	fmt.Printf("원소 수: %d\n", len(m))
}