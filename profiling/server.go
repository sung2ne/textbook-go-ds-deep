package profiling

import (
	"net/http"
	_ "net/http/pprof" // 이 import 하나로 /debug/pprof 엔드포인트가 등록됨
)

// StartProfilingServer는 프로파일링 서버를 시작합니다.
func StartProfilingServer() {
	
	// 기존 HTTP 서버와 분리된 포트에서 실행 권장
	go func() {
		http.ListenAndServe("localhost:6060", nil)
	}()
	
}