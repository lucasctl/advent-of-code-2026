package days

import (
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

func TestAllDaysRegistered(t *testing.T) {
	if len(All) != aoc.Days {
		t.Fatalf("len(All) = %d, want %d", len(All), aoc.Days)
	}
	for d := 1; d <= aoc.Days; d++ {
		s, ok := All[d]
		if !ok || s.Part1 == nil || s.Part2 == nil {
			t.Errorf("day %d not fully registered", d)
		}
	}
}

func TestWrapKeepsAnswerTypes(t *testing.T) {
	s := Wrap(func(string) int { return 42 }, func(string) string { return "ABC" })
	if got := s.Part1(""); got != 42 {
		t.Errorf("Part1 = %v, want 42", got)
	}
	if got := s.Part2(""); got != "ABC" {
		t.Errorf("Part2 = %v, want ABC", got)
	}
}
