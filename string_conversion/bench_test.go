package string_conversion

import "testing"

func BenchmarkStringToBytes(b *testing.B) {
	s := "hello, world! " + string(make([]byte, 100))
	for b.Loop() {
		_ = []byte(s) // 복사 발생
	}
}

func BenchmarkBytesToString(b *testing.B) {
	buf := []byte("hello, world! " + string(make([]byte, 100)))
	for b.Loop() {
		_ = string(buf) // 복사 발생
	}
}