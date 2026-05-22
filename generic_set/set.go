package generic_set

// Set은 comparable 타입의 제네릭 집합입니다
type Set[T comparable] struct {
	m map[T]struct{}
}

func New[T comparable](items ...T) Set[T] {
	s := Set[T]{m: make(map[T]struct{}, len(items))}
	for _, item := range items {
		s.Add(item)
	}
	return s
}

func (s *Set[T]) Add(item T) {
	s.m[item] = struct{}{}
}

func (s *Set[T]) Remove(item T) {
	delete(s.m, item)
}

func (s *Set[T]) Contains(item T) bool {
	_, ok := s.m[item]
	return ok
}

func (s *Set[T]) Len() int {
	return len(s.m)
}

// Union — 합집합
func Union[T comparable](a, b Set[T]) Set[T] {
	result := New[T]()
	for k := range a.m {
		result.Add(k)
	}
	for k := range b.m {
		result.Add(k)
	}
	return result
}

// Intersection — 교집합
func Intersection[T comparable](a, b Set[T]) Set[T] {
	result := New[T]()
	// 작은 집합 기준으로 순회
	small, large := a, b
	if a.Len() > b.Len() {
		small, large = b, a
	}
	for k := range small.m {
		if large.Contains(k) {
			result.Add(k)
		}
	}
	return result
}

// Difference — 차집합 (a - b)
func Difference[T comparable](a, b Set[T]) Set[T] {
	result := New[T]()
	for k := range a.m {
		if !b.Contains(k) {
			result.Add(k)
		}
	}
	return result
}