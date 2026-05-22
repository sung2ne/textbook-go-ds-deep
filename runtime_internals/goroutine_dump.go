package runtime_internals

import (
	"os"
	"runtime"
	"runtime/pprof"
)

// DumpGoroutines는 모든 goroutine 스택 트레이스를 출력합니다.
func DumpGoroutines() {
	pprof.Lookup("goroutine").WriteTo(os.Stdout, 1)
}

// GoroutineCount는 현재 goroutine 수를 반환합니다.
func GoroutineCount() int {
	return runtime.NumGoroutine()
}