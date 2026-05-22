package graph

import (
	"fmt"
	"testing"
)

func TestCircularDependency(t *testing.T) {
	// 모듈 의존성 그래프: A→B는 A가 B를 import
	g := NewSliceGraph(6)
	// 정상적인 의존성
	g.AddEdge(0, 1) // main → http
	g.AddEdge(0, 2) // main → db
	// 순환 의존성: auth ↔ user ↔ role (3개가 사이클)
	g.AddEdge(3, 4) // auth → user
	g.AddEdge(4, 5) // user → role
	g.AddEdge(5, 3) // role → auth (순환!)
	// 독립 모듈
	// (5번은 위에서 이미 사용)

	names := []string{"main", "http", "db", "auth", "user", "role"}
	sccs := Kosaraju(g)

	fmt.Println("강한 연결 요소:")
	for _, scc := range sccs {
		if len(scc) > 1 {
			fmt.Print("  순환 의존성 감지: ")
		} else {
			fmt.Print("  독립 모듈: ")
		}
		for i, v := range scc {
			if i > 0 {
				fmt.Print(" ↔ ")
			}
			fmt.Print(names[v])
		}
		fmt.Println()
	}
}