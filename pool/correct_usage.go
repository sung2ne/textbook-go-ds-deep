package pool

import (
	"sync"
)

// ✅ 올바른 패턴: 요청 처리에 사용할 임시 버퍼
type RequestProcessor struct {
	pool sync.Pool
}

func NewRequestProcessor() *RequestProcessor {
	return &RequestProcessor{
		pool: sync.Pool{
			New: func() interface{} {
				return make([]byte, 4096)
			},
		},
	}
}


func (p *RequestProcessor) Process(data []byte) []byte {
	// 풀에서 임시 버퍼 획득
	buf := p.pool.Get().([]byte)
	defer func() {
		// 크기가 너무 커진 버퍼는 버림 (메모리 증가 방지)
		if cap(buf) > 1<<20 { // 1MB 초과
			return
		}
		p.pool.Put(buf[:0]) // 길이 0으로 초기화 후 반환
	}()

	// 처리 로직
	result := append(buf[:0], data...)
	return result
}