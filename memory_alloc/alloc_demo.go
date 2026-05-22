package memory_alloc

import (
	"fmt"
	"runtime"
)

// AllocDemo는 다양한 크기의 메모리 할당 동작을 관찰합니다.
func AllocDemo() {
	var m1, m2 runtime.MemStats

	runtime.GC()
	runtime.ReadMemStats(&m1)

	
	// 소규모 할당: mcache에서 처리 (lock-free)
	const N = 100_000
	smallObjects := make([]*[16]byte, N)
	for i := range smallObjects {
		var arr [16]byte
		smallObjects[i] = &arr
	}

	runtime.ReadMemStats(&m2)
	fmt.Printf("100K × 16B 할당:\n")
	fmt.Printf("  HeapAlloc 증가: %d KB\n", (m2.HeapAlloc-m1.HeapAlloc)/1024)
	fmt.Printf("  Mallocs: %d\n", m2.Mallocs-m1.Mallocs)
	fmt.Printf("  총 할당 바이트: %d KB\n", (m2.TotalAlloc-m1.TotalAlloc)/1024)
	
}