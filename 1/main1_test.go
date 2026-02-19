package main

import (
	"strings"
	"testing"
)

func TestPrintTypes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		values    *[]any
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil pointer",
			values:    nil,
			wantErr:   true,
			errSubstr: "values pointer is nil",
		},
		{
			name:      "empty slice",
			values:    &[]any{},
			wantErr:   true,
			errSubstr: "values slice is empty",
		},
		{
			name:    "valid values",
			values:  &[]any{1, "go", true},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			err := printTypes(tt.values)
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
		})
	}
}

func TestMyStrconvAndConcat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		values    *[]any
		want      string
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil pointer",
			values:    nil,
			wantErr:   true,
			errSubstr: "values pointer is nil",
		},
		{
			name:      "empty slice",
			values:    &[]any{},
			wantErr:   true,
			errSubstr: "values slice is empty",
		},
		{
			name:    "valid values",
			values:  &[]any{1, 2, 3.14, "abc", true, complex64(1 + 2i)},
			want:    "123.14abctrue(1+2i)",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := mystrconvandcancat(tt.values)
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
			if got != tt.want {
				t.Fatalf("unexpected value: got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestConvertToRun(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		input     *string
		want      []rune
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil pointer",
			input:     nil,
			wantErr:   true,
			errSubstr: "string pointer is nil",
		},
		{
			name:      "empty string",
			input:     strPtr(""),
			wantErr:   true,
			errSubstr: "string is empty",
		},
		{
			name:    "valid string",
			input:   strPtr("go"),
			want:    []rune{'g', 'o'},
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := convertToRune(tt.input)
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
			if len(got) != len(tt.want) {
				t.Fatalf("unexpected rune length: got %d, want %d", len(got), len(tt.want))
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Fatalf("unexpected rune at index %d: got %q, want %q", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestHashRunesWithSalt(t *testing.T) {
	t.Parallel()

	validRunes := []rune("abc")
	emptyRunes := []rune{}
	validSalt := "go-2024"
	emptySalt := ""

	tests := []struct {
		name      string
		runes     *[]rune
		salt      *string
		want      string
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "nil runes",
			runes:     nil,
			salt:      &validSalt,
			wantErr:   true,
			errSubstr: "runes pointer is nil",
		},
		{
			name:      "empty runes",
			runes:     &emptyRunes,
			salt:      &validSalt,
			wantErr:   true,
			errSubstr: "runes slice is empty",
		},
		{
			name:      "nil salt",
			runes:     &validRunes,
			salt:      nil,
			wantErr:   true,
			errSubstr: "salt pointer is nil",
		},
		{
			name:      "empty salt",
			runes:     &validRunes,
			salt:      &emptySalt,
			wantErr:   true,
			errSubstr: "salt is empty",
		},
		{
			name:    "valid input",
			runes:   &validRunes,
			salt:    &validSalt,
			want:    "34a33a2344baf1484588f55343024eddc3c0b32237611c056d2e80b733463edb",
			wantErr: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			got, err := hashRunesWithSalt(tt.runes, tt.salt)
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
			if got != tt.want {
				t.Fatalf("unexpected hash: got %q, want %q", got, tt.want)
			}
		})
	}
}

func strPtr(s string) *string {
	return &s
}
