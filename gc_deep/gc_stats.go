package gc_deep

import (
	"fmt"
	"runtime"
)

// GCStats는 최근 GC 통계를 출력합니다.
func GCStats() {
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("GC 횟수: %d\n", m.NumGC)
	fmt.Printf("총 GC CPU: %dms\n", m.GCCPUFraction*1000)

	// 최근 256회 STW 시간
	var maxPause uint64
	for _, p := range m.PauseNs {
		if p > maxPause {
			maxPause = p
		}
	}
	fmt.Printf("최대 STW: %dμs\n", maxPause/1000)
	fmt.Printf("평균 STW: %dμs\n", m.PauseTotalNs/uint64(m.NumGC)/1000)
}