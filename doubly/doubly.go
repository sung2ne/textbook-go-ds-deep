package doubly

// Element는 양방향 연결 리스트의 노드입니다
type Element[T any] struct {
	prev, next *Element[T]
	list       *List[T]
	Value      T
}

// List는 제네릭 원형 이중 연결 리스트입니다
// sentinel(root) 노드를 사용하여 경계 조건을 단순화합니다
type List[T any] struct {
	root Element[T] // sentinel 노드
	len  int
}

// Init은 리스트를 초기화합니다
func (l *List[T]) Init() *List[T] {
	l.root.next = &l.root
	l.root.prev = &l.root
	l.len = 0
	return l
}

// New는 초기화된 리스트를 반환합니다
func New[T any]() *List[T] {
	return new(List[T]).Init()
}

// Len은 리스트의 원소 수를 반환합니다
func (l *List[T]) Len() int { return l.len }

// Front는 첫 번째 원소를 반환합니다 (비어있으면 nil)
func (l *List[T]) Front() *Element[T] {
	if l.len == 0 {
		return nil
	}
	return l.root.next
}

// Back은 마지막 원소를 반환합니다 (비어있으면 nil)
func (l *List[T]) Back() *Element[T] {
	if l.len == 0 {
		return nil
	}
	return l.root.prev
}