package main

import (
	"slices"
	"strings"
	"testing"
)

func TestSliceExample(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     *[]int
		want      []int
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil slice pointer",
			input:     nil,
			wantErr:   true,
			errSubstr: "original slice pointer is nil",
		},
		{
			name:      "empty slice",
			input:     &[]int{},
			wantErr:   true,
			errSubstr: "original slice is empty",
		},
		{
			name:    "returns only even numbers",
			input:   &[]int{1, 2, 3, 4, 5, 6},
			want:    []int{2, 4, 6},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := sliceExample(tt.input)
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
				t.Fatalf("expected no error, got %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("unexpected result: got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAddElements(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     *[]int
		num       int
		want      []int
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil slice pointer",
			input:     nil,
			num:       10,
			wantErr:   true,
			errSubstr: "slice pointer is nil",
		},
		{
			name:    "adds element to end",
			input:   &[]int{1, 2, 3},
			num:     10,
			want:    []int{1, 2, 3, 10},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := addElements(tt.input, tt.num)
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
				t.Fatalf("expected no error, got %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("unexpected result: got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestCopySlice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     *[]int
		want      []int
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil slice pointer",
			input:     nil,
			wantErr:   true,
			errSubstr: "original slice pointer is nil",
		},
		{
			name:      "empty slice",
			input:     &[]int{},
			wantErr:   true,
			errSubstr: "original slice is empty",
		},
		{
			name:    "returns independent copy",
			input:   &[]int{1, 2, 3},
			want:    []int{1, 2, 3},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := copySlice(tt.input)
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
				t.Fatalf("expected no error, got %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("unexpected result: got %v, want %v", got, tt.want)
			}

			(*tt.input)[0] = 999
			if got[0] == 999 {
				t.Fatalf("copy should be independent from source slice")
			}
		})
	}
}

func TestRemoveElement(t *testing.T) {
	t.Parallel()

	base := []int{10, 20, 30, 40}
	empty := []int{}

	tests := []struct {
		name      string
		input     *[]int
		index     int
		want      []int
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil slice pointer",
			input:     nil,
			index:     0,
			wantErr:   true,
			errSubstr: "original slice pointer is nil",
		},
		{
			name:      "empty slice",
			input:     &empty,
			index:     0,
			wantErr:   true,
			errSubstr: "original slice is empty",
		},
		{
			name:      "negative index",
			input:     &base,
			index:     -1,
			wantErr:   true,
			errSubstr: "index out of range",
		},
		{
			name:      "index out of range",
			input:     &base,
			index:     4,
			wantErr:   true,
			errSubstr: "index out of range",
		},
		{
			name:    "remove middle element",
			input:   &base,
			index:   1,
			want:    []int{10, 30, 40},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := removeElement(tt.input, tt.index)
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
				t.Fatalf("expected no error, got %v", err)
			}
			if !slices.Equal(got, tt.want) {
				t.Fatalf("unexpected result: got %v, want %v", got, tt.want)
			}
		})
	}
}
