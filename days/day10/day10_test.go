package day10

import (
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const day = 10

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
// Real rows read inputs/day10.txt and skip when it is missing, as in CI.
// Give a row a Name to tell two apart, e.g. a second example.
var cases = []aoc.Case{
	// {Part: 1, Input: example, Want: 0},
	// {Part: 1, Real: true, Want: 0},
	// {Part: 2, Input: example, Want: 0},
	// {Part: 2, Real: true, Want: 0},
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
