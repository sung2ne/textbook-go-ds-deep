package memory_alloc

import (
	"fmt"
	"runtime"
	"time"
)

// MonitorMemory는 메모리 통계를 주기적으로 출력합니다.
func MonitorMemory(interval time.Duration, done <-chan struct{}) {
	var m runtime.MemStats

	
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			runtime.ReadMemStats(&m)
			fmt.Printf("[메모리] HeapAlloc: %dMB, HeapSys: %dMB, GC횟수: %d, NextGC: %dMB\n",
				m.HeapAlloc/1024/1024,
				m.HeapSys/1024/1024,
				m.NumGC,
				m.NextGC/1024/1024,
			)
		case <-done:
			return
		}
	}
	
}