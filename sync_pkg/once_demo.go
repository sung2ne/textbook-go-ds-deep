package sync_pkg

import (
	"fmt"
	"sync"
)

// Singleton은 sync.Once로 구현한 싱글톤입니다.
type Singleton struct {
	data string
}

var (
	instance *Singleton
	once     sync.Once
)


// GetInstance는 싱글톤 인스턴스를 반환합니다.
// 여러 goroutine이 동시에 호출해도 초기화는 한 번만 됩니다.
func GetInstance() *Singleton {
	once.Do(func() {
		fmt.Println("초기화 (한 번만 실행됨)")
		instance = &Singleton{data: "initialized"}
	})
	return instance
}


func OnceDemo() {
	var wg sync.WaitGroup
	for i := 0; i < 10; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			s := GetInstance()
			_ = s
		}()
	}
	wg.Wait()
	// "초기화 (한 번만 실행됨)"는 딱 한 번만 출력됩니다.
}