package channel

import (
	"fmt"
	"time"
)

// TimeoutDemo는 타임아웃 패턴을 보여줍니다.
func TimeoutDemo(ch <-chan int) {
	
	select {
	case v := <-ch:
		fmt.Printf("수신: %d\n", v)
	case <-time.After(1 * time.Second):
		fmt.Println("타임아웃: 1초 내에 데이터 없음")
	}
	
}

// NonBlockingDemo는 논블로킹 채널 연산을 보여줍니다.
func NonBlockingDemo(ch chan int) {
	
	// 논블로킹 송신
	select {
	case ch <- 42:
		fmt.Println("전송 성공")
	default:
		fmt.Println("채널 꽉 참 - 전송 스킵")
	}

	// 논블로킹 수신
	select {
	case v := <-ch:
		fmt.Printf("수신: %d\n", v)
	default:
		fmt.Println("채널 비어있음 - 수신 스킵")
	}
	
}