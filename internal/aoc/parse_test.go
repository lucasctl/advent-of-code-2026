package aoc

import (
	"slices"
	"testing"
)

func TestLines(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string
	}{
		{"trailing newline", "a\nb\n", []string{"a", "b"}},
		{"no trailing newline", "a\nb", []string{"a", "b"}},
		{"crlf", "a\r\nb\r\n", []string{"a", "b"}},
		{"keeps inner blank lines", "a\n\nb\n", []string{"a", "", "b"}},
		{"empty", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Lines(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Lines(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}

func TestInts(t *testing.T) {
	got := Ints("x=-3, y=12 z 7\n-0")
	want := []int{-3, 12, 7, 0}
	if !slices.Equal(got, want) {
		t.Errorf("Ints = %v, want %v", got, want)
	}
	// A dash between digits is a range separator, not a minus sign.
	if got, want := Ints("10-14,-2-5 x-3"), []int{10, 14, -2, 5, -3}; !slices.Equal(got, want) {
		t.Errorf("Ints(ranges) = %v, want %v", got, want)
	}
	if got := Ints("no numbers"); len(got) != 0 {
		t.Errorf("Ints(no numbers) = %v, want empty", got)
	}
}

func TestMustAtoi(t *testing.T) {
	if got := MustAtoi(" 42 "); got != 42 {
		t.Errorf("MustAtoi = %d, want 42", got)
	}
	defer func() {
		if recover() == nil {
			t.Error("MustAtoi(\"x\") did not panic")
		}
	}()
	MustAtoi("x")
}

func TestBlocks(t *testing.T) {
	tests := []struct {
		name, in string
		want     []string
	}{
		{"two blocks", "a\nb\n\nc\n", []string{"a\nb", "c"}},
		{"crlf", "a\r\nb\r\n\r\nc\r\n", []string{"a\nb", "c"}},
		{"extra trailing newlines", "a\n\nb\n\n\n", []string{"a", "b"}},
		{"single block", "a\nb\n", []string{"a\nb"}},
		{"empty", "", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Blocks(tt.in); !slices.Equal(got, tt.want) {
				t.Errorf("Blocks(%q) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
