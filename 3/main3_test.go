package main

import (
	"strings"
	"testing"
)

func TestStringIntMap_Exists(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func() *StringIntMap
		key       string
		want      bool
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "empty key",
			setup:     InitMap,
			key:       "",
			wantErr:   true,
			errSubstr: "key is empty",
		},
		{
			name:      "map is empty",
			setup:     func() *StringIntMap { return &StringIntMap{} },
			key:       "a",
			wantErr:   true,
			errSubstr: "map is empty",
		},
		{
			name:  "key exists",
			setup: func() *StringIntMap { m := InitMap(); m.Add("a", 10); return m },
			key:   "a",
			want:  true,
		},
		{
			name:  "key missing",
			setup: func() *StringIntMap { m := InitMap(); m.Add("a", 10); return m },
			key:   "b",
			want:  false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := tt.setup()
			got, err := m.Exists(tt.key)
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
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Fatalf("unexpected result: got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestStringIntMap_Get(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		setup     func() *StringIntMap
		key       string
		want      int
		wantOK    bool
		wantErr   bool
		errSubstr string
	}{
		{
			name:      "empty key",
			setup:     InitMap,
			key:       "",
			wantErr:   true,
			errSubstr: "key is empty",
		},
		{
			name:      "map is empty",
			setup:     func() *StringIntMap { return &StringIntMap{} },
			key:       "a",
			wantErr:   true,
			errSubstr: "map is empty",
		},
		{
			name:   "key exists",
			setup:  func() *StringIntMap { m := InitMap(); m.Add("a", 10); return m },
			key:    "a",
			want:   10,
			wantOK: true,
		},
		{
			name:   "key missing",
			setup:  func() *StringIntMap { m := InitMap(); m.Add("a", 10); return m },
			key:    "b",
			want:   0,
			wantOK: false,
		},
	}

	for _, tt := range tests {
		tt := tt
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			m := tt.setup()
			got, ok, err := m.Get(tt.key)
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
				t.Fatalf("unexpected error: %v", err)
			}
			if ok != tt.wantOK || got != tt.want {
				t.Fatalf("unexpected result: got=%d ok=%v, want=%d ok=%v", got, ok, tt.want, tt.wantOK)
			}
		})
	}
}

func TestStringIntMap_Add_Remove_Copy(t *testing.T) {
	t.Parallel()

	m := InitMap()
	m.Add("a", 10)
	m.Add("b", 20)

	cp, err := m.Copy()
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(cp) != 2 {
		t.Fatalf("expected copy size 2, got %d", len(cp))
	}

	cp["a"] = 99
	v, ok, err := m.Get("a")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok || v != 10 {
		t.Fatalf("expected original not to change, got v=%d ok=%v", v, ok)
	}

	m.Remove("a")
	ok, err = m.Exists("a")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatalf("expected key a to be removed")
	}
}

func TestStringIntMap_Copy_Empty(t *testing.T) {
	t.Parallel()

	m := &StringIntMap{}
	_, err := m.Copy()
	if err == nil {
		t.Fatalf("expected error for empty map")
	}
}
