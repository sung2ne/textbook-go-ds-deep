package graph

// UnionFind는 disjoint set union 자료구조입니다.
type UnionFind struct {
	parent []int
	rank   []int
	count  int // 집합 개수
}


// NewUnionFind는 n개의 원소를 가진 UnionFind를 생성합니다.
// 초기에는 각 원소가 자신만의 집합입니다.
func NewUnionFind(n int) *UnionFind {
	parent := make([]int, n)
	rank := make([]int, n)
	for i := range parent {
		parent[i] = i // 각 원소의 부모는 자기 자신
	}
	return &UnionFind{parent: parent, rank: rank, count: n}
}

// Find는 x가 속한 집합의 root를 반환합니다.
// 경로 압축(path compression)으로 평탄화합니다.
func (uf *UnionFind) Find(x int) int {
	if uf.parent[x] != x {
		uf.parent[x] = uf.Find(uf.parent[x]) // 경로 압축
	}
	return uf.parent[x]
}

// Union은 x와 y가 속한 집합을 합칩니다.
// 이미 같은 집합이면 false를 반환합니다.
func (uf *UnionFind) Union(x, y int) bool {
	rootX := uf.Find(x)
	rootY := uf.Find(y)
	if rootX == rootY {
		return false // 이미 같은 집합
	}

	// rank 기반 합집합: 작은 트리를 큰 트리 아래에
	if uf.rank[rootX] < uf.rank[rootY] {
		uf.parent[rootX] = rootY
	} else if uf.rank[rootX] > uf.rank[rootY] {
		uf.parent[rootY] = rootX
	} else {
		uf.parent[rootY] = rootX
		uf.rank[rootX]++
	}

	uf.count--
	return true
}

// Connected는 x와 y가 같은 집합에 있는지 확인합니다.
func (uf *UnionFind) Connected(x, y int) bool {
	return uf.Find(x) == uf.Find(y)
}

// Count는 집합의 개수를 반환합니다.
func (uf *UnionFind) Count() int {
	return uf.count
}