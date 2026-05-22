package patterns

// 처리기 — 슬라이스를 매번 새로 만들지 않고 재사용
type Processor struct {
	buf []int
}

func (p *Processor) Process(data []int) []int {
	// 기존 슬라이스 재사용
	if cap(p.buf) < len(data) {
		p.buf = make([]int, 0, len(data)*2) // 더 크게 할당
	}
	p.buf = p.buf[:0] // 길이만 0으로

	for _, v := range data {
		if v > 0 {
			p.buf = append(p.buf, v*2)
		}
	}
	return p.buf
}