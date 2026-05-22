package goroutine

import (
	"fmt"
	"runtime"
	"time"
)

// PreemptionDemo는 Go 1.14+ 비동기 선점을 보여줍니다.
func PreemptionDemo() {
	runtime.GOMAXPROCS(1) // 단일 P로 테스트

	
	done := make(chan bool)

	// CPU 바운드 goroutine: 무한 루프
	go func() {
		i := 0
		for {
			select {
			case <-done:
				return
			default:
				i++
			}
		}
	}()

	// 이 goroutine도 실행됩니다 (Go 1.14+ 비동기 선점 덕분에)
	go func() {
		time.Sleep(100 * time.Millisecond)
		fmt.Println("나도 실행됐습니다!")
		done <- true
	}()

	time.Sleep(500 * time.Millisecond)
	
}