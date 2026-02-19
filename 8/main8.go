package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

type Semaphore struct {
	remaining int32
	mu        sync.Mutex
	done      chan struct{}
	closed    bool
}

func InitNewSemaphore() *Semaphore {
	done := make(chan struct{})
	close(done)

	return &Semaphore{
		remaining: 0,
		done:      done,
		closed:    true,
	}
}

func (s *Semaphore) Add(num int) error {
	if s == nil {
		return fmt.Errorf("semaphore is nil")
	}
	if num == 0 {
		return nil
	}

	newVal := atomic.AddInt32(&s.remaining, int32(num))
	if newVal < 0 {
		atomic.AddInt32(&s.remaining, int32(-num))
		return fmt.Errorf("negative counter")
	}

	prev := newVal - int32(num)
	if num > 0 && prev == 0 {
		s.mu.Lock()
		if s.closed {
			s.done = make(chan struct{})
			s.closed = false
		}
		s.mu.Unlock()
	}

	if newVal == 0 {
		s.mu.Lock()
		if !s.closed {
			close(s.done)
			s.closed = true
		}
		s.mu.Unlock()
	}

	return nil
}

func (s *Semaphore) Done() error {
	return s.Add(-1)
}

func (s *Semaphore) Wait() error {
	if s == nil {
		return fmt.Errorf("semaphore is nil")
	}
	<-s.done
	return nil
}

func main() {
	fmt.Println("task 8")
}
