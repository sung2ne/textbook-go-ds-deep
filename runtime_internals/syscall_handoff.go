package runtime_internals

import (
	"fmt"
	"os"
	"sync"
	"time"
)

// SyscallHandoffDemo는 syscall 시 P handoff를 관찰합니다.
func SyscallHandoffDemo() {
	
	start := time.Now()

	done := make(chan struct{})

	// syscall을 유발하는 goroutine (파일 I/O)
	go func() {
		defer close(done)
		// os.Stdout.Write는 syscall 유발
		fmt.Fprintln(os.Stdout, "I/O 작업 중...")
	}()

	// 다른 goroutine들 (syscall이 있어도 계속 실행됨)
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			time.Sleep(10 * time.Millisecond)
		}(i)
	}

	<-done
	wg.Wait()
	fmt.Printf("총 시간: %v\n", time.Since(start))
	
}