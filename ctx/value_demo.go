package ctx

import (
	"context"
	"fmt"
)

// contextKey는 타입 안전한 컨텍스트 키입니다.
// unexported 타입을 사용해 다른 패키지의 키와 충돌을 방지합니다.
type contextKey string

const (
	requestIDKey contextKey = "requestID"
	userIDKey    contextKey = "userID"
)


// WithRequestID는 요청 ID를 컨텍스트에 추가합니다.
func WithRequestID(ctx context.Context, id string) context.Context {
	return context.WithValue(ctx, requestIDKey, id)
}

// GetRequestID는 컨텍스트에서 요청 ID를 꺼냅니다.
func GetRequestID(ctx context.Context) (string, bool) {
	id, ok := ctx.Value(requestIDKey).(string)
	return id, ok
}

func ValueDemo() {
	ctx := context.Background()
	ctx = WithRequestID(ctx, "req-12345")

	// 여러 함수를 거치며 ctx 전달
	processRequest(ctx)
}

func processRequest(ctx context.Context) {
	if id, ok := GetRequestID(ctx); ok {
		fmt.Printf("[%s] 요청 처리 중\n", id)
	}
}