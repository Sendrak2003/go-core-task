package main

import (
	"strings"
	"testing"
	"time"
)

func TestSemaphore_WaitReturnsImmediatelyOnZero(t *testing.T) {
	t.Parallel()

	s := InitNewSemaphore()
	done := make(chan struct{})

	go func() {
		defer close(done)
		if err := s.Wait(); err != nil {
			t.Errorf("unexpected wait error: %v", err)
		}
	}()

	select {
	case <-done:
	case <-time.After(200 * time.Millisecond): //проверям не перестал ли ждать наш канал
		t.Fatalf("wait should not block on zero counter")
	}
}

func TestSemaphore_WaitBlocksUntilDone(t *testing.T) {
	t.Parallel()

	s := InitNewSemaphore()
	if err := s.Add(2); err != nil {
		t.Fatalf("add failed: %v", err)
	}

	waitDone := make(chan struct{})
	go func() {
		defer close(waitDone)
		if err := s.Wait(); err != nil {
			t.Errorf("unexpected wait error: %v", err)
		}
	}()

	select {
	case <-waitDone:
		t.Fatalf("wait returned too early")
	case <-time.After(80 * time.Millisecond):
	}

	if err := s.Done(); err != nil {
		t.Fatalf("done failed: %v", err)
	}

	select {
	case <-waitDone:
		t.Fatalf("wait returned too early after one done")
	case <-time.After(80 * time.Millisecond):
	}

	if err := s.Done(); err != nil {
		t.Fatalf("done failed: %v", err)
	}

	select {
	case <-waitDone:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("wait did not unblock after all done calls")
	}
}

func TestSemaphore_NegativeCounter(t *testing.T) {
	t.Parallel()

	s := InitNewSemaphore()
	err := s.Done()
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !strings.Contains(err.Error(), "negative counter") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestSemaphore_ReuseAfterCompletion(t *testing.T) {
	t.Parallel()

	s := InitNewSemaphore()

	if err := s.Add(1); err != nil {
		t.Fatalf("add failed: %v", err)
	}
	if err := s.Done(); err != nil {
		t.Fatalf("done failed: %v", err)
	}
	if err := s.Wait(); err != nil {
		t.Fatalf("wait failed: %v", err)
	}

	if err := s.Add(1); err != nil {
		t.Fatalf("second add failed: %v", err)
	}

	waitDone := make(chan struct{})
	go func() {
		defer close(waitDone)
		if err := s.Wait(); err != nil {
			t.Errorf("unexpected wait error: %v", err)
		}
	}()

	select {
	case <-waitDone:
		t.Fatalf("wait returned too early in reused cycle")
	case <-time.After(80 * time.Millisecond):
	}

	if err := s.Done(); err != nil {
		t.Fatalf("second done failed: %v", err)
	}

	select {
	case <-waitDone:
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("wait did not return after second cycle completion")
	}
}

func TestSemaphore_NilReceiver(t *testing.T) {
	t.Parallel()

	var s *Semaphore
	if err := s.Add(1); err == nil {
		t.Fatalf("expected add error on nil receiver")
	}
	if err := s.Wait(); err == nil {
		t.Fatalf("expected wait error on nil receiver")
	}
}
