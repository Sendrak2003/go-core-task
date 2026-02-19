package main

import (
	"strings"
	"testing"
	"time"
)

func TestGeneratorRandomNumber_InvalidArgs(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		count int
		max   int
	}{
		{name: "count is zero", count: 0, max: 10},
		{name: "count is negative", count: -1, max: 10},
		{name: "max is zero", count: 5, max: 0},
		{name: "max is negative", count: 5, max: -10},
		{name: "both invalid", count: 0, max: 0},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ch, err := GeneratorRandomNumber(tt.count, tt.max)
			if err == nil {
				t.Fatalf("expected error, got nil")
			}
			if ch != nil {
				t.Fatalf("expected nil channel on error")
			}
			if !strings.Contains(err.Error(), "count and max must be > 0") {
				t.Fatalf("unexpected error text: %v", err)
			}
		})
	}
}

func TestGeneratorRandomNumber_ValidFlow(t *testing.T) {
	t.Parallel()

	const count = 50
	const max = 7

	ch, err := GeneratorRandomNumber(count, max)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}
	if ch == nil {
		t.Fatalf("expected non-nil channel")
	}

	values := make([]int, 0, count)
	for v := range ch {
		values = append(values, v)
		if v < 0 || v >= max {
			t.Fatalf("value out of range: got %d, expected [0, %d)", v, max)
		}
	}

	if len(values) != count {
		t.Fatalf("unexpected number of values: got %d, want %d", len(values), count)
	}
}

func TestGeneratorRandomNumber_ChannelCloses(t *testing.T) {
	t.Parallel()

	ch, err := GeneratorRandomNumber(3, 10)
	if err != nil {
		t.Fatalf("expected nil error, got %v", err)
	}

	timeout := time.After(2 * time.Second)
	readCount := 0
	for {
		select {
		case _, ok := <-ch:
			if !ok {
				if readCount != 3 {
					t.Fatalf("unexpected number of values before close: got %d, want %d", readCount, 3)
				}
				return
			}
			readCount++
		case <-timeout:
			t.Fatalf("timeout waiting for channel close")
		}
	}
}
