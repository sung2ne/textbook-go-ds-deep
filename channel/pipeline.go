package channel

// Pipeline은 채널 파이프라인 패턴입니다.
func Pipeline() <-chan int {
	
	// 1단계: 숫자 생성
	gen := func(nums ...int) <-chan int {
		out := make(chan int)
		go func() {
			for _, n := range nums {
				out <- n
			}
			close(out)
		}()
		return out
	}

	// 2단계: 제곱 계산
	sq := func(in <-chan int) <-chan int {
		out := make(chan int)
		go func() {
			for n := range in {
				out <- n * n
			}
			close(out)
		}()
		return out
	}

	// 파이프라인 연결
	c := gen(2, 3, 4, 5)
	return sq(c)
	
}