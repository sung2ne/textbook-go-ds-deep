package memory_alloc

import (
	"fmt"
	"runtime"
)

func LargeAllocDemo() {
	var m1, m2 runtime.MemStats
	runtime.GC()
	runtime.ReadMemStats(&m1)

	
	// 대형 객체: mheap에서 직접 할당
	large := make([]byte, 1<<20) // 1MB
	_ = large

	runtime.ReadMemStats(&m2)
	fmt.Printf("1MB 대형 할당:\n")
	fmt.Printf("  HeapSys 증가: %d KB\n", (m2.HeapSys-m1.HeapSys)/1024)
	fmt.Printf("  Mallocs: %d\n", m2.Mallocs-m1.Mallocs)
	
}