package sync_pkg

import (
	"fmt"
	"net/http"
	"sync"
)

// HandlerRegistry는 sync.Map을 사용한 핸들러 등록소입니다.
// 핸들러는 서버 시작 시 등록(쓰기)되고, 이후 요청마다 조회(읽기)됩니다.
type HandlerRegistry struct {
	handlers sync.Map
}


// Register는 핸들러를 등록합니다.
func (r *HandlerRegistry) Register(path string, h http.HandlerFunc) {
	r.handlers.Store(path, h)
}

// Get은 경로에 맞는 핸들러를 반환합니다.
// 이 연산은 락 없이 처리됩니다 (read 맵에 있는 경우).
func (r *HandlerRegistry) Get(path string) (http.HandlerFunc, bool) {
	v, ok := r.handlers.Load(path)
	if !ok {
		return nil, false
	}
	return v.(http.HandlerFunc), true
}


func HandlerRegistryDemo() {
	reg := &HandlerRegistry{}
	reg.Register("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintln(w, "Hello")
	})

	h, ok := reg.Get("/")
	fmt.Printf("핸들러 찾음: %v\n", ok)
	_ = h
}