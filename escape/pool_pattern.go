package escape

import (
	"bytes"
	"sync"
)

var bufPool = sync.Pool{
	New: func() interface{} {
		return new(bytes.Buffer)
	},
}


// GetBuffer는 풀에서 Buffer를 가져옵니다.
func GetBuffer() *bytes.Buffer {
	return bufPool.Get().(*bytes.Buffer)
}

// PutBuffer는 Buffer를 풀에 반환합니다.
// 반드시 Reset() 후 반환해야 합니다.
func PutBuffer(buf *bytes.Buffer) {
	buf.Reset()
	bufPool.Put(buf)
}

// ProcessData는 풀에서 버퍼를 빌려 사용합니다.
func ProcessData(data string) string {
	buf := GetBuffer()
	defer PutBuffer(buf)

	buf.WriteString("processed: ")
	buf.WriteString(data)
	return buf.String()
}