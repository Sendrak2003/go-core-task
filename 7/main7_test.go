package main

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestFanIn_EmptyInput(t *testing.T) {
	t.Parallel()

	ch, err := FanIn()
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if ch != nil {
		t.Fatalf("expected nil channel on error")
	}
	if !strings.Contains(err.Error(), "Slice is empty") {
		t.Fatalf("unexpected error text: %v", err)
	}
}

func TestFanIn_MergesValues(t *testing.T) {
	t.Parallel()

	ch1 := make(chan *any)
	ch2 := make(chan *any)

	a := any("Hello")
	b := any(42)
	c := any(3.14)

	go func() {
		defer close(ch1)
		ch1 <- &a
		ch1 <- &b
	}()

	go func() {
		defer close(ch2)
		ch2 <- &c
	}()

	out, err := FanIn(ch1, ch2)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	got := collectWithTimeout(t, out, 2*time.Second)
	gotNorm := normalizeAny(got)
	slices.Sort(gotNorm)

	wantNorm := []string{fmt.Sprint(a), fmt.Sprint(b), fmt.Sprint(c)}
	slices.Sort(wantNorm)

	if !slices.Equal(gotNorm, wantNorm) {
		t.Fatalf("unexpected merged values: got %v, want %v", gotNorm, wantNorm)
	}
}

func TestFanIn_SkipsNilPointers(t *testing.T) {
	t.Parallel()

	ch1 := make(chan *any)
	ch2 := make(chan *any)

	a := any("x")
	b := any(100)

	go func() {
		defer close(ch1)
		ch1 <- &a
		ch1 <- nil
	}()

	go func() {
		defer close(ch2)
		ch2 <- nil
		ch2 <- &b
	}()

	out, err := FanIn(ch1, ch2)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	got := collectWithTimeout(t, out, 2*time.Second)
	gotNorm := normalizeAny(got)
	slices.Sort(gotNorm)

	wantNorm := []string{fmt.Sprint(a), fmt.Sprint(b)}
	slices.Sort(wantNorm)

	if !slices.Equal(gotNorm, wantNorm) {
		t.Fatalf("unexpected values after nil filtering: got %v, want %v", gotNorm, wantNorm)
	}
}

func collectWithTimeout(t *testing.T, ch <-chan any, timeout time.Duration) []any {
	t.Helper()

	res := make([]any, 0)
	timer := time.After(timeout)
	for {
		select {
		case v, ok := <-ch:
			if !ok {
				return res
			}
			res = append(res, v)
		case <-timer:
			t.Fatalf("timeout waiting fan-in channel to close")
		}
	}
}

func normalizeAny(values []any) []string {
	res := make([]string, 0, len(values))
	for _, v := range values {
		res = append(res, fmt.Sprint(v))
	}
	return res
}
