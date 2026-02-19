package main

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestGenerateUint8(t *testing.T) {
	t.Parallel()

	ch, err := GenerateUint8(0)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if ch != nil {
		t.Fatalf("expected nil channel on error")
	}
	if !strings.Contains(err.Error(), "count must be > 0") {
		t.Fatalf("unexpected error: %v", err)
	}

	const count = 20
	ch, err = GenerateUint8(count)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	values := make([]uint8, 0, count)
	for v := range ch {
		values = append(values, v)
	}

	if len(values) != count {
		t.Fatalf("unexpected generated count: got %d, want %d", len(values), count)
	}
}

func TestCubePipeline(t *testing.T) {
	t.Parallel()

	out, err := CubePipeline(nil)
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if out != nil {
		t.Fatalf("expected nil channel on error")
	}
	if !strings.Contains(err.Error(), "input channel is nil") {
		t.Fatalf("unexpected error: %v", err)
	}

	in := make(chan uint8)
	out, err = CubePipeline(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	go func() {
		defer close(in)
		in <- 2
		in <- 3
		in <- 4
	}()

	got := make([]float64, 0, 3)
	for v := range out {
		got = append(got, v)
	}

	want := []float64{8, 27, 64}
	if !slices.Equal(got, want) {
		t.Fatalf("unexpected pipeline result: got %v, want %v", got, want)
	}
}

func TestCubePipeline_ClosesOutput(t *testing.T) {
	t.Parallel()

	in := make(chan uint8)
	out, err := CubePipeline(in)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	close(in)

	select {
	case _, ok := <-out:
		if ok {
			t.Fatalf("expected closed output channel")
		}
	case <-time.After(200 * time.Millisecond):
		t.Fatalf("timeout waiting output channel to close")
	}
}
