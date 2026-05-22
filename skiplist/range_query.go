package skiplist

// Range는 [from, to] 범위의 모든 키-값 쌍을 반환합니다.
func (sl *SkipList[K, V]) Range(from, to K) []struct{ K K; V V } {
	result := []struct{ K K; V V }{}
	cur := sl.head

	// from 직전까지 이동
	for i := sl.level - 1; i >= 0; i-- {
		for cur.forward[i] != nil && cur.forward[i].key < from {
			cur = cur.forward[i]
		}
	}

	// 레벨 0에서 범위 수집
	cur = cur.forward[0]
	for cur != nil && cur.key <= to {
		result = append(result, struct{ K K; V V }{cur.key, cur.value})
		cur = cur.forward[0]
	}
	return result
}