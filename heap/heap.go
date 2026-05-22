package heap

// MinHeap은 슬라이스 기반 min-heap입니다
type MinHeap struct {
	data []int
}

// Push는 값을 추가하고 힙 속성을 복원합니다 — O(log n)
func (h *MinHeap) Push(val int) {
	h.data = append(h.data, val)
	h.siftUp(len(h.data) - 1)
}

// siftUp은 인덱스 i의 원소를 위로 올립니다
func (h *MinHeap) siftUp(i int) {
	for i > 0 {
		parent := (i - 1) / 2
		if h.data[parent] <= h.data[i] {
			break // 힙 속성 만족
		}
		h.data[parent], h.data[i] = h.data[i], h.data[parent]
		i = parent
	}
}

// Pop은 최솟값을 꺼내고 힙 속성을 복원합니다 — O(log n)
func (h *MinHeap) Pop() (int, bool) {
	if len(h.data) == 0 {
		return 0, false
	}
	min := h.data[0]
	last := len(h.data) - 1
	h.data[0] = h.data[last] // 루트에 마지막 원소 이동
	h.data = h.data[:last]
	if len(h.data) > 0 {
		h.siftDown(0)
	}
	return min, true
}

// siftDown은 인덱스 i의 원소를 아래로 내립니다
func (h *MinHeap) siftDown(i int) {
	n := len(h.data)
	for {
		smallest := i
		left := 2*i + 1
		right := 2*i + 2

		if left < n && h.data[left] < h.data[smallest] {
			smallest = left
		}
		if right < n && h.data[right] < h.data[smallest] {
			smallest = right
		}
		if smallest == i {
			break // 이미 올바른 위치
		}
		h.data[i], h.data[smallest] = h.data[smallest], h.data[i]
		i = smallest
	}
}

// Peek는 최솟값을 조회합니다 (제거하지 않음) — O(1)
func (h *MinHeap) Peek() (int, bool) {
	if len(h.data) == 0 {
		return 0, false
	}
	return h.data[0], true
}