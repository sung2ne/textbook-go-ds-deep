package profiling

import (
	"os"
	"runtime/pprof"
)

// RunWithCPUProfile은 함수를 CPU 프로파일링과 함께 실행합니다.
func RunWithCPUProfile(filename string, fn func()) error {
	
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()

	if err := pprof.StartCPUProfile(f); err != nil {
		return err
	}
	defer pprof.StopCPUProfile()

	fn()
	return nil
	
}

// WriteHeapProfile은 현재 힙 상태를 파일에 씁니다.
func WriteHeapProfile(filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer f.Close()
	return pprof.WriteHeapProfile(f)
}