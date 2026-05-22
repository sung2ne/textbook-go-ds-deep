package pool

import (
	"bytes"
	"fmt"
	"sync"
)

// 전역 버퍼 풀
var bufferPool = sync.Pool{
	// New는 풀이 비어있을 때 새 객체를 만드는 함수입니다.
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}


// SerializeJSON은 데이터를 JSON으로 직렬화합니다.
// bytes.Buffer를 풀에서 재사용합니다.
func SerializeJSON(data map[string]string) string {
	// 풀에서 버퍼 가져오기
	buf := bufferPool.Get().(*bytes.Buffer)
	// 반드시 반환 (defer로 보장)
	defer func() {
		buf.Reset()
		bufferPool.Put(buf)
	}()

	buf.WriteByte('{')
	first := true
	for k, v := range data {
		if !first {
			buf.WriteByte(',')
		}
		fmt.Fprintf(buf, `"%s":"%s"`, k, v)
		first = false
	}
	buf.WriteByte('}')

	return buf.String()
}