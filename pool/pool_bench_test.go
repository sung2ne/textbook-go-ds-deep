package pool

import (
	"bytes"
	"sync"
	"testing"
)

func BenchmarkWithoutPool(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			buf := new(bytes.Buffer)
			buf.WriteString("hello world")
			_ = buf.String()
			// buf는 GC 대상이 됨
		}
	})
}

var globalPool = sync.Pool{
	New: func() interface{} { return new(bytes.Buffer) },
}

func BenchmarkWithPool(b *testing.B) {
	b.ReportAllocs()
	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			buf := globalPool.Get().(*bytes.Buffer)
			buf.WriteString("hello world")
			_ = buf.String()
			buf.Reset()
			globalPool.Put(buf)
		}
	})
}