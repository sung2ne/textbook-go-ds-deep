package graph

import (
	"sync"
	"sync/atomic"
)

// ParallelBFS는 goroutine pool로 BFS 레벨을 병렬 처리합니다.
// workerCount는 사용할 goroutine 수입니다.
func ParallelBFS(g *SliceGraph, start, workerCount int) []int {
	// atomic으로 방문 표시: 0=미방문, 1=방문
	visited := make([]int32, g.n)
	order := make([]int, 0, g.n)
	var mu sync.Mutex

	
	currentLevel := []int{start}
	atomic.StoreInt32(&visited[start], 1)

	for len(currentLevel) > 0 {
		nextLevel := make([]int, 0)
		var nextMu sync.Mutex

		// 현재 레벨을 workerCount개의 goroutine에 분배
		chunkSize := (len(currentLevel) + workerCount - 1) / workerCount
		var wg sync.WaitGroup

		for i := 0; i < workerCount && i*chunkSize < len(currentLevel); i++ {
			wg.Add(1)
			start := i * chunkSize
			end := start + chunkSize
			if end > len(currentLevel) {
				end = len(currentLevel)
			}
			chunk := currentLevel[start:end]

			go func(chunk []int) {
				defer wg.Done()
				localNext := make([]int, 0)

				for _, v := range chunk {
					for _, next := range g.Neighbors(v) {
						// CAS: 0을 1로 바꾸는 데 성공하면 최초 방문
						if atomic.CompareAndSwapInt32(&visited[next], 0, 1) {
							localNext = append(localNext, next)
						}
					}
				}

				if len(localNext) > 0 {
					nextMu.Lock()
					nextLevel = append(nextLevel, localNext...)
					nextMu.Unlock()
				}
			}(chunk)
		}

		wg.Wait()

		// 방문 순서 기록 (순서 보장 필요 없으면 이 부분 제거 가능)
		mu.Lock()
		order = append(order, currentLevel...)
		mu.Unlock()

		currentLevel = nextLevel
	}
	

	return order
}