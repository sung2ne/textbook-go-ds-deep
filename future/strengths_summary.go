package future

// Go 자료구조의 강점을 보여주는 단일 파일 요약

import (
	"cmp"
	"sync"
	"sync/atomic"
)

// 1. 슬라이스: 연속 메모리, GC 친화적
type Slice[T any] []T

// 2. 맵: 해시맵, 제네릭 아직 지원 안 함(map[K]V만)
var _ map[string]int

// 3. 제네릭 덕분에 타입 안전한 컨테이너
type OrderedSet[T cmp.Ordered] struct {
	items []T
}

// 4. sync 패키지: mutex, RWMutex, WaitGroup, Once, Pool
var _ sync.Mutex
var _ sync.Map

// 5. atomic: 단일 값 원자 연산
var _ atomic.Int64
var _ atomic.Pointer[int]

// 6. channel: goroutine 간 통신 (CSP 철학)
var _ chan int
var _ chan<- int
var _ <-chan int