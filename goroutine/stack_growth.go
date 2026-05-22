package goroutine

import (
	"fmt"
	"runtime"
)

// StackGrowthDemo는 goroutine 스택 성장을 측정합니다.
func StackGrowthDemo() {
	
	// 각 goroutine의 초기 스택 크기 측정
	var m1, m2 runtime.MemStats

	runtime.GC()
	runtime.ReadMemStats(&m1)

	var done = make(chan struct{})
	for i := 0; i < 10000; i++ {
		go func() {
			<-done
		}()
	}

	runtime.ReadMemStats(&m2)
	fmt.Printf("10,000개 goroutine 생성:\n")
	fmt.Printf("  HeapSys 증가: %d KB\n", (m2.HeapSys-m1.HeapSys)/1024)
	fmt.Printf("  goroutine당 평균: ~%d bytes\n", (m2.HeapSys-m1.HeapSys)/10000)

	close(done)
	
}