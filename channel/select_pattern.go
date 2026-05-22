package channel

import (
	"fmt"
	"time"
)

// SelectDemo는 select 패턴을 보여줍니다.
func SelectDemo() {
	ch1 := make(chan string)
	ch2 := make(chan string)

	
	go func() {
		time.Sleep(100 * time.Millisecond)
		ch1 <- "ch1에서 왔어요"
	}()

	go func() {
		time.Sleep(50 * time.Millisecond)
		ch2 <- "ch2에서 왔어요"
	}()

	// 두 번 select: 준비된 채널에서 수신
	for i := 0; i < 2; i++ {
		select {
		case msg := <-ch1:
			fmt.Println("ch1:", msg)
		case msg := <-ch2:
			fmt.Println("ch2:", msg)
		}
	}
	
}