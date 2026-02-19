package main

import (
	"slices"
	"sort"
	"strings"
	"testing"
)

func TestIntersection(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		a         *[]int
		b         *[]int
		wantHas   bool
		want      []int
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil a",
			a:         nil,
			b:         &[]int{1},
			wantErr:   true,
			errSubstr: "first slice is nil or empty",
		},
		{
			name:      "empty a",
			a:         &[]int{},
			b:         &[]int{1},
			wantErr:   true,
			errSubstr: "first slice is nil or empty",
		},
		{
			name:      "nil b",
			a:         &[]int{1},
			b:         nil,
			wantErr:   true,
			errSubstr: "second slice is nil or empty",
		},
		{
			name:      "empty b",
			a:         &[]int{1},
			b:         &[]int{},
			wantErr:   true,
			errSubstr: "second slice is nil or empty",
		},
		{
			name:    "example",
			a:       &[]int{65, 3, 58, 678, 64},
			b:       &[]int{64, 2, 3, 43},
			wantHas: true,
			want:    []int{64, 3},
		},
		{
			name:    "no intersection",
			a:       &[]int{1, 2},
			b:       &[]int{3, 4},
			wantHas: false,
			want:    []int{},
		},
		{
			name:    "duplicates preserved from b",
			a:       &[]int{1, 2, 3},
			b:       &[]int{2, 2, 3},
			wantHas: true,
			want:    []int{2, 2, 3},
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			gotHas, got, err := intersection(tt.a, tt.b)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil")
				}
				if !strings.Contains(err.Error(), tt.errSubstr) {
					t.Fatalf("expected error containing %q, got %q", tt.errSubstr, err.Error())
				}
				return
			}

			if err != nil {
				t.Fatalf("expected nil error, got %v", err)
			}
			if gotHas != tt.wantHas {
				t.Fatalf("unexpected has: got %v, want %v", gotHas, tt.wantHas)
			}

			gotSorted := append([]int(nil), got...)
			wantSorted := append([]int(nil), tt.want...)
			sort.Ints(gotSorted)
			sort.Ints(wantSorted)
			if !slices.Equal(gotSorted, wantSorted) {
				t.Fatalf("unexpected intersection: got %v, want %v", got, tt.want)
			}
		})
	}
}
