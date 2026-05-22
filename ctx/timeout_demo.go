package ctx

import (
	"context"
	"fmt"
	"time"
)

// FetchWithTimeout은 타임아웃이 있는 작업입니다.
func FetchWithTimeout(url string) error {
	
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel() // 함수가 끝나면 반드시 cancel 호출!

	// 취소를 지원하는 방식으로 작업 수행
	result := make(chan error, 1)
	go func() {
		// 실제로는 네트워크 요청 등
		time.Sleep(3 * time.Second)
		result <- nil
	}()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return ctx.Err() // context.DeadlineExceeded
	}
	
}