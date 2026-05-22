package channel

import (
	"fmt"
	"time"
)

// UnbufferedDemo는 언버퍼드 채널의 동기화 특성을 보여줍니다.
func UnbufferedDemo() {
	
	ch := make(chan int) // 버퍼 없음

	go func() {
		fmt.Println("송신자: 데이터 준비 중...")
		time.Sleep(100 * time.Millisecond)
		fmt.Println("송신자: 전송 시작 (수신자 대기까지 블록)")
		ch <- 42
		fmt.Println("송신자: 전송 완료 (수신자가 받음)")
	}()

	time.Sleep(200 * time.Millisecond)
	fmt.Println("수신자: 수신 대기 시작")
	v := <-ch
	fmt.Printf("수신자: 받은 값 = %d\n", v)
	
}