package ctx

import (
	"context"
	"fmt"
	"time"
)

// ❌ goroutine 누수 예제
func leakyFunction() {
	ch := make(chan int)
	go func() {
		time.Sleep(1 * time.Hour) // 아무도 기다리지 않는 긴 작업
		ch <- 42                  // 아무도 받지 않으면 영원히 블록
	}()
	// ch를 읽지 않고 함수 종료 → goroutine 누수!
}


// ✅ context로 goroutine 누수 방지
func cleanFunction(ctx context.Context) <-chan int {
	ch := make(chan int, 1) // 버퍼 1로 발신자 블록 방지
	go func() {
		select {
		case <-time.After(1 * time.Hour):
			ch <- 42
		case <-ctx.Done():
			fmt.Println("작업 취소됨")
			// ch에 아무것도 보내지 않고 정상 종료
		}
	}()
	return ch
}


func NoLeakDemo() {
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	result := cleanFunction(ctx)
	select {
	case v := <-result:
		fmt.Println("결과:", v)
	case <-ctx.Done():
		fmt.Println("타임아웃")
	}
}