package main

import (
	"slices"
	"strings"
	"testing"
)

func TestDifference(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		slice1    *[]string
		slice2    *[]string
		want      []string
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil slice1",
			slice1:    nil,
			slice2:    &[]string{"a"},
			wantErr:   true,
			errSubstr: "first slice is nil or empty",
		},
		{
			name:      "empty slice1",
			slice1:    &[]string{},
			slice2:    &[]string{"a"},
			wantErr:   true,
			errSubstr: "first slice is nil or empty",
		},
		{
			name:      "nil slice2",
			slice1:    &[]string{"a"},
			slice2:    nil,
			wantErr:   true,
			errSubstr: "second slice is nil or empty",
		},
		{
			name:      "empty slice2",
			slice1:    &[]string{"a"},
			slice2:    &[]string{},
			wantErr:   true,
			errSubstr: "second slice is nil or empty",
		},
		{
			name:    "difference by slice1 order",
			slice1:  &[]string{"apple", "banana", "cherry", "date", "43", "lead", "gno1"},
			slice2:  &[]string{"banana", "date", "fig"},
			want:    []string{"apple", "cherry", "43", "lead", "gno1"},
			wantErr: false,
		},
		{
			name:    "all elements excluded",
			slice1:  &[]string{"a", "b"},
			slice2:  &[]string{"a", "b", "c"},
			want:    []string{},
			wantErr: false,
		},
		{
			name:    "duplicates preserved",
			slice1:  &[]string{"a", "a", "b"},
			slice2:  &[]string{"b"},
			want:    []string{"a", "a"},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := difference(tt.slice1, tt.slice2)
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
			if !slices.Equal(got, tt.want) {
				t.Fatalf("unexpected result: got %v, want %v", got, tt.want)
			}
		})
	}
}
