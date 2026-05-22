package concurrent

import (
	"sync"
	"sync/atomic"
)

// MutexCounter는 mutex를 사용합니다.
type MutexCounter struct {
	mu sync.Mutex
	n  int
}

func (c *MutexCounter) Inc() {
	c.mu.Lock()
	c.n++
	c.mu.Unlock()
}

func (c *MutexCounter) Value() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.n
}

// AtomicCounter는 atomic을 사용합니다.
type AtomicCounter struct {
	n int64
}

func (c *AtomicCounter) Inc() {
	atomic.AddInt64(&c.n, 1)
}

func (c *AtomicCounter) Value() int64 {
	return atomic.LoadInt64(&c.n)
}


// ChannelCounter는 channel을 사용합니다.
// channel이 카운터 소유자 역할을 합니다.
type ChannelCounter struct {
	incCh  chan struct{}
	readCh chan int
	done   chan struct{}
}

func NewChannelCounter() *ChannelCounter {
	c := &ChannelCounter{
		incCh:  make(chan struct{}, 100),
		readCh: make(chan int),
		done:   make(chan struct{}),
	}
	go c.run()
	return c
}

func (c *ChannelCounter) run() {
	n := 0
	for {
		select {
		case <-c.incCh:
			n++
		case c.readCh <- n:
		case <-c.done:
			return
		}
	}
}

func (c *ChannelCounter) Inc() {
	c.incCh <- struct{}{}
}

func (c *ChannelCounter) Value() int {
	return <-c.readCh
}

func (c *ChannelCounter) Stop() {
	close(c.done)
}