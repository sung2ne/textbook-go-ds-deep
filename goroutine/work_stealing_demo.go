package goroutine

import (
	"fmt"
	"runtime"
	"sync"
	"time"
)

// WorkStealingDemo는 work stealing 효과를 보여줍니다.
func WorkStealingDemo() {
	runtime.GOMAXPROCS(4) // 4개의 P 사용

	var wg sync.WaitGroup
	start := time.Now()

	
	// 100개의 작업을 goroutine으로 병렬 처리
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// 각 작업은 1ms 소요
			time.Sleep(time.Millisecond)
			_ = id
		}(i)
	}

	wg.Wait()
	elapsed := time.Since(start)
	fmt.Printf("100개 작업 완료: %v (이론적 최소: 25ms with 4 P)\n", elapsed)
	
}