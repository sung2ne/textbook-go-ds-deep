package alloc_impact

import (
	"strings"
	"testing"
)

// 문자열 연결 — 매번 새 문자열 할당
func concatBad(parts []string) string {
	result := ""
	for _, p := range parts {
		result += p // 매번 새 문자열 생성
	}
	return result
}

// strings.Builder — 한 번만 할당
func concatGood(parts []string) string {
	var b strings.Builder
	b.Grow(totalLen(parts)) // 필요한 크기 예측해서 미리 할당
	for _, p := range parts {
		b.WriteString(p)
	}
	return b.String()
}

func totalLen(parts []string) int {
	n := 0
	for _, p := range parts {
		n += len(p)
	}
	return n
}

func BenchmarkConcatBad(b *testing.B) {
	parts := make([]string, 100)
	for i := range parts {
		parts[i] = "hello"
	}
	b.ResetTimer()
	for b.Loop() {
		_ = concatBad(parts)
	}
}

func BenchmarkConcatGood(b *testing.B) {
	parts := make([]string, 100)
	for i := range parts {
		parts[i] = "hello"
	}
	b.ResetTimer()
	for b.Loop() {
		_ = concatGood(parts)
	}
}