package main

import (
	"net/http"
	_ "net/http/pprof" // 이 임포트 하나로 /debug/pprof 엔드포인트 활성화
)

func main() {
	http.ListenAndServe(":8080", nil)
}