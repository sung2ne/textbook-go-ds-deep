package escape

import "testing"

type BigStruct struct {
	data [1000]int
}

// ❌ 포인터 반환: 힙 할당
func newBigStructPtr() *BigStruct {
	return &BigStruct{}
}

// ✅ 값 반환: 스택 할당 (충분히 작으면)
// 하지만 BigStruct는 8KB, 복사 비용도 고려해야 함
func newBigStructVal() BigStruct {
	return BigStruct{}
}

func BenchmarkPointerReturn(b *testing.B) {
	b.ReportAllocs()
	var sink *BigStruct
	for i := 0; i < b.N; i++ {
		sink = newBigStructPtr()
	}
	_ = sink
}

func BenchmarkValueReturn(b *testing.B) {
	b.ReportAllocs()
	var sink BigStruct
	for i := 0; i < b.N; i++ {
		sink = newBigStructVal()
	}
	_ = sink
}