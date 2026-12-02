package day02

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const day = 2

// Paste the example from the puzzle page here. The leading newline is
// stripped, so the text starts on its own line. Delete the nolint line once a
// row below uses it.
//
//nolint:unused // only the commented rows below use it so far
var example = `
`

// One row per check. A part with no row is not checked, so fill them in as you
// go: example rows while you work, a real row once the site accepts your
// answer. 0 (or "") is a real answer, not a placeholder. Want takes an int or
// a string, whatever the part returns.
//
// Real rows read inputs/day02.txt and skip when it is missing, as in CI.
// Give a row a Name to tell two apart, e.g. a second example.
var cases = []aoc.Case{
	{Part: 1, Input: "obbvb", Want: 16},
	{Part: 1, Input: "roygbv", Want: 11},
	{Part: 1, Input: "vbgyor", Want: 30},
	{Part: 1, Input: "vvvvvv", Want: 35},
	{Part: 2, Input: "rybryb", Want: 32},
	{Part: 2, Input: "vrvbvg", Want: 33},
}

func TestDay(t *testing.T) {
	aoc.Run(t, day, Part1, Part2, cases)
}

func BenchmarkPart1(b *testing.B) {
	input := aoc.TestInput(b, day)
	for b.Loop() {
		Part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := aoc.TestInput(b, day)
	for b.Loop() {
		Part2(input)
	}
}

func TestDistance(t *testing.T) {
	tests := []struct {
		name string
		from int
		to   int
		want int
	}{
		{name: "0 to 1", from: 0, to: 1, want: 1},
		{name: "6 to 6", from: 6, to: 6, want: 6},
		{name: "1 to 0", from: 1, to: 0, want: 5},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := distance(tt.from, tt.to)
			assert.Equal(t, tt.want, got)
		})
	}
}
