package pool

import (
	"runtime"
	"sync"
	"testing"
)

// Pool은 GC 시 비워집니다!
func PoolGCBehaviorDemo(t *testing.T) {
	var pool sync.Pool
	pool.New = func() interface{} { return new(int) }

	// 객체 추가
	x := new(int)
	*x = 42
	pool.Put(x)

	// GC 실행
	runtime.GC()

	// 풀이 비워졌을 수 있음! New가 호출됨
	y := pool.Get().(*int)
	// *y는 0 (새로 만든 객체)이거나 42 (풀에서 살아남은 경우)
	_ = y
}