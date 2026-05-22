package graph

import "fmt"

// NetworkMonitor는 실시간 네트워크 연결 모니터입니다.
type NetworkMonitor struct {
	uf *UnionFind
	n  int
}


// NewNetworkMonitor는 n개 컴퓨터 네트워크 모니터를 생성합니다.
func NewNetworkMonitor(n int) *NetworkMonitor {
	return &NetworkMonitor{uf: NewUnionFind(n), n: n}
}

// Connect는 두 컴퓨터를 연결하고, 전체가 연결됐는지 반환합니다.
func (nm *NetworkMonitor) Connect(a, b int) bool {
	nm.uf.Union(a, b)
	return nm.uf.Count() == 1
}

// IsFullyConnected는 모든 컴퓨터가 연결됐는지 확인합니다.
func (nm *NetworkMonitor) IsFullyConnected() bool {
	return nm.uf.Count() == 1
}

func ExampleNetworkMonitor() {
	monitor := NewNetworkMonitor(5)
	connections := [][2]int{{0, 1}, {1, 2}, {3, 4}, {2, 3}}
	for _, c := range connections {
		connected := monitor.Connect(c[0], c[1])
		fmt.Printf("연결 %d-%d 후 전체 연결: %v\n", c[0], c[1], connected)
	}
	// 출력:
	// 연결 0-1 후 전체 연결: false
	// 연결 1-2 후 전체 연결: false
	// 연결 3-4 후 전체 연결: false
	// 연결 2-3 후 전체 연결: true
}