package generics

// Sizer — Len() 메서드가 있는 타입
type Sizer interface {
	Len() int
}

// LargestContainer — 가장 큰 컨테이너를 반환
func LargestContainer[T Sizer](containers []T) T {
	if len(containers) == 0 {
		var zero T
		return zero
	}
	largest := containers[0]
	for _, c := range containers[1:] {
		if c.Len() > largest.Len() {
			largest = c
		}
	}
	return largest
}