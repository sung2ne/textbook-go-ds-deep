package runtime_internals

import (
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
)

// WorkStealingObservation은 work stealing이 일어나는 상황을 만듭니다.
func WorkStealingObservation() {
	runtime.GOMAXPROCS(4)
	var counter int64

	
	var wg sync.WaitGroup
	// 불균등한 작업 분배
	// P0에 100개, 나머지에는 0개
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			// 짧은 작업 → work stealing으로 여러 P가 처리
			atomic.AddInt64(&counter, 1)
		}(i)
	}

	wg.Wait()
	fmt.Printf("완료: %d goroutine 처리됨\n", atomic.LoadInt64(&counter))
	
}