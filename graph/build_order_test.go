package graph

import (
	"fmt"
	"testing"
)

func TestBuildOrder(t *testing.T) {
	// 패키지 의존성: A→B는 A가 B에 의존함 (B를 먼저 빌드)
	packages := map[string]int{"main": 0, "api": 1, "db": 2, "config": 3, "utils": 4}
	names := []string{"main", "api", "db", "config", "utils"}

	g := NewTopoGraph(5)
	// main은 api, db에 의존
	g.AddEdge(packages["api"], packages["main"])
	g.AddEdge(packages["db"], packages["main"])
	// api는 config에 의존
	g.AddEdge(packages["config"], packages["api"])
	// db는 config, utils에 의존
	g.AddEdge(packages["config"], packages["db"])
	g.AddEdge(packages["utils"], packages["db"])

	order, err := KahnSort(g)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("빌드 순서:")
	for i, v := range order {
		fmt.Printf("  %d. %s\n", i+1, names[v])
	}
	// 가능한 출력:
	// 1. config
	// 2. utils
	// 3. api
	// 4. db
	// 5. main
}