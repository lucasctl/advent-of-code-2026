package day04

import (
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
	"github.com/stretchr/testify/assert"
)

const day = 4

// Paste the example from the puzzle page here. The leading newline is
// stripped, so the text starts on its own line. Delete the nolint line once a
// row below uses it.
//
//nolint:unused // only the commented rows below use it so far
var (
	example1          = "o??v???y"
	example2          = "??bg?v??"
	example3          = "??b?????"
	example1Multiline = `rgbrgbrgbr
?rv
o??v???y
??bg?v??
??b?????
???`
	example2Multiline = `rro??
?g 
?g??? 
??r????? 
??g? 
?? 
yy?v?o 
???v 
b?g?? 
?y??v?or 
????r?o 
?? 
????? 
?r??v?r 
`
)

// One row per check. A part with no row is not checked, so fill them in as you
// go: example rows while you work, a real row once the site accepts your
// answer. 0 (or "") is a real answer, not a placeholder. Want takes an int or
// a string, whatever the part returns.
//
// Real rows read inputs/day04.txt and skip when it is missing, as in CI.
// Give a row a Name to tell two apart, e.g. a second example.
var cases = []aoc.Case{
	{Part: 1, Input: example1Multiline, Want: 16},
	{Part: 2, Input: example2Multiline, Want: 16},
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

func TestPossibleWithNInstructions(t *testing.T) {
	tests := []struct {
		name  string
		input string
		n     int
		want  bool
	}{
		{name: "example1-false", input: example1, n: 3, want: false},
		{name: "example1-true", input: example1, n: 5, want: true},
		{name: "example2-false", input: example2, n: 3, want: false},
		{name: "example2-true", input: example2, n: 4, want: true},
		{name: "example3-true", input: example3, n: 1, want: true},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			assert.Equal(t, test.want, possibleWithNInstructions(test.input, test.n))
		})
	}
}
