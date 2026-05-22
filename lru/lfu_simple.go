package lru

import "container/heap"

// lfuItem은 LFU 캐시의 항목입니다.
type lfuItem struct {
	key   string
	value int
	freq  int
	index int // heap에서의 위치
}

// lfuHeap은 최소 힙 (빈도 기준)입니다.
type lfuHeap []*lfuItem

func (h lfuHeap) Len() int            { return len(h) }
func (h lfuHeap) Less(i, j int) bool  { return h[i].freq < h[j].freq }
func (h lfuHeap) Swap(i, j int)       { h[i], h[j] = h[j], h[i]; h[i].index = i; h[j].index = j }
func (h *lfuHeap) Push(x interface{}) { item := x.(*lfuItem); item.index = len(*h); *h = append(*h, item) }
func (h *lfuHeap) Pop() interface{}   { old := *h; n := len(old); item := old[n-1]; *h = old[:n-1]; return item }

// LFUCache는 O(log n) 접근의 단순 LFU 캐시입니다.
// (O(1) LFU는 더 복잡한 구조가 필요합니다)
type LFUCache struct {
	cap int
	m   map[string]*lfuItem
	h   *lfuHeap
}

func NewLFUCache(cap int) *LFUCache {
	h := &lfuHeap{}
	heap.Init(h)
	return &LFUCache{cap: cap, m: make(map[string]*lfuItem), h: h}
}