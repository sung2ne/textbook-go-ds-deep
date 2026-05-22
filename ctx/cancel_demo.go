package ctx

import (
	"context"
	"fmt"
	"time"
)

// CancelDemo는 context 취소 전파를 보여줍니다.
func CancelDemo() {
	
	parent, parentCancel := context.WithCancel(context.Background())
	defer parentCancel()

	child, childCancel := context.WithCancel(parent)
	defer childCancel()

	// 자식 goroutine 시작
	go func() {
		select {
		case <-child.Done():
			fmt.Println("자식: 취소됨, 이유:", child.Err())
		case <-time.After(5 * time.Second):
			fmt.Println("자식: 타임아웃")
		}
	}()

	time.Sleep(100 * time.Millisecond)
	fmt.Println("부모 취소!")
	parentCancel() // 부모를 취소하면 자식도 취소됨

	time.Sleep(50 * time.Millisecond)
	// 출력: 자식: 취소됨, 이유: context canceled
	
}