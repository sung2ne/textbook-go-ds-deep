package graph

import (
	"sync"
)

// ParallelBFSSyncMap은 sync.Map으로 방문 표시를 관리합니다.
func ParallelBFSSyncMap(g *Graph, start, workerCount int) []int {
	var visited sync.Map
	order := make([]int, 0)
	var orderMu sync.Mutex

	
	visited.Store(start, true)
	currentLevel := []int{start}

	for len(currentLevel) > 0 {
		nextLevel := make([]int, 0)
		var nextMu sync.Mutex
		var wg sync.WaitGroup

		chunkSize := (len(currentLevel) + workerCount - 1) / workerCount

		for i := 0; i < workerCount && i*chunkSize < len(currentLevel); i++ {
			wg.Add(1)
			begin := i * chunkSize
			end := begin + chunkSize
			if end > len(currentLevel) {
				end = len(currentLevel)
			}
			chunk := currentLevel[begin:end]

			go func(chunk []int) {
				defer wg.Done()
				localNext := []int{}

				for _, v := range chunk {
					for _, next := range g.Neighbors(next) {
						// LoadOrStore: 이미 있으면 false, 처음이면 true
						if _, loaded := visited.LoadOrStore(next, true); !loaded {
							localNext = append(localNext, next)
						}
					}
				}

				nextMu.Lock()
				nextLevel = append(nextLevel, localNext...)
				nextMu.Unlock()
			}(chunk)
		}

		wg.Wait()

		orderMu.Lock()
		order = append(order, currentLevel...)
		orderMu.Unlock()

		currentLevel = nextLevel
	}
	

	return order
}