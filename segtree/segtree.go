package segtree

// SegTree는 구간 합 세그먼트 트리입니다
type SegTree struct {
	n    int
	tree []int
}

// NewSegTree는 슬라이스에서 세그먼트 트리를 구성합니다 — O(n)
func NewSegTree(data []int) *SegTree {
	n := len(data)
	tree := make([]int, 4*n)
	st := &SegTree{n: n, tree: tree}
	st.build(data, 0, 0, n-1)
	return st
}

func (st *SegTree) build(data []int, node, start, end int) {
	if start == end {
		st.tree[node] = data[start]
		return
	}
	mid := (start + end) / 2
	st.build(data, 2*node+1, start, mid)
	st.build(data, 2*node+2, mid+1, end)
	st.tree[node] = st.tree[2*node+1] + st.tree[2*node+2]
}

// Query는 [l, r] 구간의 합을 반환합니다 — O(log n)
func (st *SegTree) Query(l, r int) int {
	return st.query(0, 0, st.n-1, l, r)
}

func (st *SegTree) query(node, start, end, l, r int) int {
	if r < start || end < l {
		return 0 // 범위 밖
	}
	if l <= start && end <= r {
		return st.tree[node] // 완전히 포함
	}
	mid := (start + end) / 2
	return st.query(2*node+1, start, mid, l, r) +
		st.query(2*node+2, mid+1, end, l, r)
}

// Update는 인덱스 i의 값을 변경합니다 — O(log n)
func (st *SegTree) Update(i, val int) {
	st.update(0, 0, st.n-1, i, val)
}

func (st *SegTree) update(node, start, end, i, val int) {
	if start == end {
		st.tree[node] = val
		return
	}
	mid := (start + end) / 2
	if i <= mid {
		st.update(2*node+1, start, mid, i, val)
	} else {
		st.update(2*node+2, mid+1, end, i, val)
	}
	st.tree[node] = st.tree[2*node+1] + st.tree[2*node+2]
}