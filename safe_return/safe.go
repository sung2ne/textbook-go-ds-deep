package safe_return

// 안전하게 슬라이스 반환
func getChunk(data []byte, start, end int) []byte {
	return data[start:end:end] // full slice expression으로 용량 제한
}