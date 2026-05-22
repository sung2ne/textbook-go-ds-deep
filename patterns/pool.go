package patterns

import (
	"sync"
)

var bufPool = sync.Pool{
	New: func() interface{} {
		buf := make([]byte, 0, 4096)
		return &buf
	},
}

func processWithPool(data []byte) []byte {
	buf := bufPool.Get().(*[]byte)
	defer bufPool.Put(buf)

	*buf = (*buf)[:0] // 길이 리셋, 용량 유지

	// buf를 이용한 처리
	for _, b := range data {
		*buf = append(*buf, b^0xFF) // 비트 반전 예시
	}

	// 복사해서 반환 (pool에 반납해야 하므로)
	result := make([]byte, len(*buf))
	copy(result, *buf)
	return result
}