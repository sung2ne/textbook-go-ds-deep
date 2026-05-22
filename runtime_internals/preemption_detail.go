package runtime_internals

import (
	"fmt"
	"runtime"
	"sync/atomic"
	"time"
)

// PreemptionDetail은 비동기 선점을 상세히 보여줍니다.
func PreemptionDetail() {
	runtime.GOMAXPROCS(1)

	var preempted int64

	
	// CPU 바운드 루프
	go func() {
		n := int64(0)
		for {
			n++
			if n%10_000_000 == 0 {
				// 10ms마다 SIGURG로 선점됨
				atomic.AddInt64(&preempted, 1)
			}
		}
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Printf("선점 횟수: ~%d (100ms 동안)\n", atomic.LoadInt64(&preempted))
	
}