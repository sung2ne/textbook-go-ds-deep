package concurrent

import (
	"fmt"
	"sync"
)

// WorkerPool은 channel 기반 worker pool입니다.
func WorkerPool(jobs []int, numWorkers int) []int {
	
	jobCh := make(chan int, len(jobs))
	resultCh := make(chan int, len(jobs))

	// worker goroutine들 시작
	var wg sync.WaitGroup
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for job := range jobCh {
				resultCh <- job * job // 제곱 계산
			}
		}()
	}

	// 작업 전송
	for _, job := range jobs {
		jobCh <- job
	}
	close(jobCh)

	// 모든 worker 완료 후 result 채널 닫기
	go func() {
		wg.Wait()
		close(resultCh)
	}()

	// 결과 수집
	results := []int{}
	for r := range resultCh {
		results = append(results, r)
	}
	return results
	
}