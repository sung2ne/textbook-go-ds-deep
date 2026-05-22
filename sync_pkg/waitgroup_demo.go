package sync_pkg

import (
	"fmt"
	"sync"
	"time"
)

func WaitGroupDemo() {
	var wg sync.WaitGroup

	
	for i := 1; i <= 5; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done() // 완료 시 반드시 호출
			time.Sleep(time.Duration(id) * 10 * time.Millisecond)
			fmt.Printf("Worker %d 완료\n", id)
		}(i)
	}

	wg.Wait() // 모든 goroutine이 Done()을 호출할 때까지 블록
	fmt.Println("모든 worker 완료")
	
}