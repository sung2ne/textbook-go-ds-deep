package generics

import "cmp" // Go 1.21+, 이전 버전은 golang.org/x/exp/constraints

// MinValue — 두 값 중 작은 것을 반환
func MinValue[T cmp.Ordered](a, b T) T {
	if a < b {
		return a
	}
	return b
}

// OrderedSet — 정렬된 고유값 집합
type OrderedSet[T cmp.Ordered] struct {
	items []T
}

func (s *OrderedSet[T]) Insert(item T) {
	// 이진 탐색으로 삽입 위치 찾기
	lo, hi := 0, len(s.items)
	for lo < hi {
		mid := (lo + hi) / 2
		if s.items[mid] < item {
			lo = mid + 1
		} else if s.items[mid] > item {
			hi = mid
		} else {
			return // 이미 존재
		}
	}
	// lo 위치에 삽입
	s.items = append(s.items, item) // 공간 확장
	copy(s.items[lo+1:], s.items[lo:])
	s.items[lo] = item
}

func (s *OrderedSet[T]) Contains(item T) bool {
	lo, hi := 0, len(s.items)
	for lo < hi {
		mid := (lo + hi) / 2
		if s.items[mid] < item {
			lo = mid + 1
		} else if s.items[mid] > item {
			hi = mid
		} else {
			return true
		}
	}
	return false
}