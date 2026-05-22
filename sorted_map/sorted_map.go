package sorted_map

import (
	"cmp"
	"slices"
)

type entry[K cmp.Ordered, V any] struct {
	key K
	val V
}

// SortedMap은 키 순서가 유지되는 맵입니다
type SortedMap[K cmp.Ordered, V any] struct {
	entries []entry[K, V]
}

func (m *SortedMap[K, V]) Set(key K, val V) {
	idx, found := slices.BinarySearchFunc(m.entries, key, func(e entry[K, V], k K) int {
		return cmp.Compare(e.key, k)
	})
	if found {
		m.entries[idx].val = val
	} else {
		m.entries = append(m.entries, entry[K, V]{})
		copy(m.entries[idx+1:], m.entries[idx:])
		m.entries[idx] = entry[K, V]{key: key, val: val}
	}
}

func (m *SortedMap[K, V]) Get(key K) (V, bool) {
	idx, found := slices.BinarySearchFunc(m.entries, key, func(e entry[K, V], k K) int {
		return cmp.Compare(e.key, k)
	})
	if found {
		return m.entries[idx].val, true
	}
	var zero V
	return zero, false
}

// Range는 [lo, hi] 범위의 키를 순서대로 순회합니다
func (m *SortedMap[K, V]) Range(lo, hi K, fn func(K, V) bool) {
	start, _ := slices.BinarySearchFunc(m.entries, lo, func(e entry[K, V], k K) int {
		return cmp.Compare(e.key, k)
	})
	for i := start; i < len(m.entries); i++ {
		if m.entries[i].key > hi {
			break
		}
		if !fn(m.entries[i].key, m.entries[i].val) {
			break
		}
	}
}