package atomic_pkg

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func BasicAtomicDemo() {
	var counter int64

	var wg sync.WaitGroup
	
	for i := 0; i < 1000; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			atomic.AddInt64(&counter, 1)
		}()
	}
	wg.Wait()
	

	fmt.Println("카운터:", atomic.LoadInt64(&counter)) // 항상 1000
}