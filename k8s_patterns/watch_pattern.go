package k8s_patterns

import "fmt"

// EventType은 변경 이벤트 타입입니다.
type EventType string

const (
	Added    EventType = "ADDED"
	Modified EventType = "MODIFIED"
	Deleted  EventType = "DELETED"
)

// Event는 리소스 변경 이벤트입니다.
type Event struct {
	Type   EventType
	Object interface{}
}

// FakeWatcher는 Watch 패턴의 단순화 구현입니다.
type FakeWatcher struct {
	ResultChan chan Event
	stopped    bool
}


func NewFakeWatcher() *FakeWatcher {
	return &FakeWatcher{
		ResultChan: make(chan Event, 100),
	}
}

// Add는 ADDED 이벤트를 전송합니다.
func (w *FakeWatcher) Add(obj interface{}) {
	w.ResultChan <- Event{Type: Added, Object: obj}
}

// Modify는 MODIFIED 이벤트를 전송합니다.
func (w *FakeWatcher) Modify(obj interface{}) {
	w.ResultChan <- Event{Type: Modified, Object: obj}
}

// Stop은 Watch를 중단합니다.
func (w *FakeWatcher) Stop() {
	if !w.stopped {
		w.stopped = true
		close(w.ResultChan)
	}
}

// WatchDemo는 Watch 패턴 사용 예제입니다.
func WatchDemo() {
	watcher := NewFakeWatcher()

	// 컨트롤러 goroutine: 이벤트 처리
	go func() {
		for event := range watcher.ResultChan {
			switch event.Type {
			case Added:
				fmt.Printf("새 리소스 생성: %v\n", event.Object)
			case Modified:
				fmt.Printf("리소스 변경: %v\n", event.Object)
			case Deleted:
				fmt.Printf("리소스 삭제: %v\n", event.Object)
			}
		}
		fmt.Println("Watch 종료")
	}()

	// 이벤트 생성
	watcher.Add("pod-1")
	watcher.Modify("pod-1 (status: Running)")
	watcher.Stop()
}