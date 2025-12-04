package api

import (
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var Shutdown = &shutdown{
	ch: make(chan struct{}, 100),
}

type shutdown struct {
	sync.Mutex

	counter int `desc:"监听者计数器"`
	ch      chan struct{}
}

// 注册监听者
func (s *shutdown) Register() {
	s.Lock()
	defer s.Unlock()

	s.counter++
}

// 触发关机
func (s *shutdown) Trigger(wait time.Duration) {
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	defer close(s.ch)
	for i := 0; i < int(s.counter); i++ {
		s.ch <- struct{}{}
	}

	time.Sleep(wait)
}

func (s *shutdown) Done() <-chan struct{} {
	return s.ch
}
