package heap

// HeapSort는 슬라이스를 in-place로 정렬합니다 — O(n log n)
func HeapSort(data []int) {
	n := len(data)

	// 1단계: max-heap 구성
	for i := n/2 - 1; i >= 0; i-- {
		siftDownMax(data, i, n)
	}

	// 2단계: 하나씩 꺼내며 정렬
	for i := n - 1; i > 0; i-- {
		data[0], data[i] = data[i], data[0] // 최댓값을 끝으로
		siftDownMax(data, 0, i)
	}
}

func siftDownMax(data []int, i, n int) {
	for {
		largest := i
		left := 2*i + 1
		right := 2*i + 2

		if left < n && data[left] > data[largest] {
			largest = left
		}
		if right < n && data[right] > data[largest] {
			largest = right
		}
		if largest == i {
			break
		}
		data[i], data[largest] = data[largest], data[i]
		i = largest
	}
}