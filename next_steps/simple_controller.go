package next_steps

import (
	"context"
	"fmt"
	"time"
)

// Resource는 관리할 리소스입니다.
type Resource struct {
	Name      string
	DesiredState string
	CurrentState string
}

// SimpleController는 reconciliation 루프의 뼈대입니다.
type SimpleController struct {
	resources map[string]*Resource
	workqueue chan string
}

func NewSimpleController() *SimpleController {
	return &SimpleController{
		resources: make(map[string]*Resource),
		workqueue: make(chan string, 100),
	}
}

// Reconcile은 리소스를 원하는 상태로 만듭니다.
func (c *SimpleController) Reconcile(name string) error {
	res, ok := c.resources[name]
	if !ok {
		return fmt.Errorf("리소스 없음: %s", name)
	}

	if res.CurrentState != res.DesiredState {
		fmt.Printf("[%s] 조정 중: %s → %s\n", name, res.CurrentState, res.DesiredState)
		// 실제 작업 수행
		res.CurrentState = res.DesiredState
	}
	return nil
}

// Run은 컨트롤러 루프를 실행합니다.
func (c *SimpleController) Run(ctx context.Context) {
	for {
		select {
		case name := <-c.workqueue:
			if err := c.Reconcile(name); err != nil {
				fmt.Println("오류:", err)
				// 재시도 큐에 추가 (backoff 포함)
				go func(n string) {
					time.Sleep(time.Second)
					c.workqueue <- n
				}(name)
			}
		case <-ctx.Done():
			return
		}
	}
}