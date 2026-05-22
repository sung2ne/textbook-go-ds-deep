package channel

import "fmt"

// BufferedDemo는 버퍼드 채널의 비동기 특성을 보여줍니다.
func BufferedDemo() {
	
	ch := make(chan int, 3) // 버퍼 크기 3

	// 버퍼가 꽉 찰 때까지 블록 없이 송신
	ch <- 1
	ch <- 2
	ch <- 3
	fmt.Printf("버퍼 사용: %d/%d\n", len(ch), cap(ch))

	// 버퍼가 꽉 찼으므로 다음 송신은 블록 (goroutine에서 해야 함)
	go func() {
		ch <- 4 // 수신자가 하나 가져가기 전까지 대기
		fmt.Println("4번 전송 완료")
	}()

	// 수신: 버퍼에서 순서대로 꺼냄 (FIFO)
	fmt.Println(<-ch) // 1
	fmt.Println(<-ch) // 2
	fmt.Println(<-ch) // 3
	fmt.Println(<-ch) // 4 (goroutine이 넣은 것)
	
}