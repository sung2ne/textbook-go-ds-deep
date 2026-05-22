package fenwick

// Fenwick은 Binary Indexed Tree(Fenwick Tree)입니다
type Fenwick struct {
	tree []int
	n    int
}

func New(n int) *Fenwick {
	return &Fenwick{tree: make([]int, n+1), n: n}
}

// Update는 인덱스 i(1-based)에 delta를 더합니다 — O(log n)
func (f *Fenwick) Update(i, delta int) {
	for i <= f.n {
		f.tree[i] += delta
		i += i & (-i) // 최하위 비트만큼 이동
	}
}

// Query는 [1, i](1-based) 구간의 합을 반환합니다 — O(log n)
func (f *Fenwick) Query(i int) int {
	sum := 0
	for i > 0 {
		sum += f.tree[i]
		i -= i & (-i) // 최하위 비트 제거
	}
	return sum
}

// RangeQuery는 [l, r](1-based) 구간의 합을 반환합니다 — O(log n)
func (f *Fenwick) RangeQuery(l, r int) int {
	if l == 1 {
		return f.Query(r)
	}
	return f.Query(r) - f.Query(l-1)
}