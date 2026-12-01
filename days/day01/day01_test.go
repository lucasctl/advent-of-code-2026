package day01

import (
	"strconv"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const day = 1

// Paste the example from the puzzle page here. The leading newline is
// stripped, so the text starts on its own line.
var example = `
57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76
`

// One row per check. A part with no row is not checked, so fill them in as you
// go: example rows while you work, a real row once the site accepts your
// answer. 0 (or "") is a real answer, not a placeholder. Want takes an int or
// a string, whatever the part returns.
//
// Real rows read inputs/day01.txt and skip when it is missing, as in CI.
// Give a row a Name to tell two apart, e.g. a second example.
var cases = []aoc.Case{
	{Part: 1, Input: example, Want: 186276},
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

func TestParseIntegers(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []int
	}{
		{name: "one per line", input: "1\n2\n3", want: []int{1, 2, 3}},
		{name: "trailing newline", input: "4\n5\n", want: []int{4, 5}},
		{name: "empty", input: "", want: []int{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseIntegers(tt.input)
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestParseIntegersInvalid(t *testing.T) {
	_, err := parseIntegers("1\nabc\n3")
	assert.ErrorIs(t, err, strconv.ErrSyntax)
}

func TestCountFrequency(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  map[int]int
	}{
		{name: "empty", input: []int{}, want: map[int]int{}},
		{name: "single", input: []int{1, 1, 1, 1}, want: map[int]int{1: 4}},
		{name: "various", input: []int{1, 1, 2, 2, 2, 3, 3, 3, 3, 4}, want: map[int]int{1: 2, 2: 3, 3: 4, 4: 1}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, countFrequency(tt.input))
		})
	}
}

// Counts are distinct in each case, so the order is fully defined even
// without a tie-break rule.
func TestSortedByFrequency(t *testing.T) {
	tests := []struct {
		name  string
		input []int
		want  []int
	}{
		{name: "nil slice", input: nil, want: nil},
		{name: "empty slice", input: []int{}, want: nil},
		{name: "single value", input: []int{7, 7, 7}, want: []int{7}},
		{name: "most frequent first", input: []int{1, 2, 2, 3, 3, 3}, want: []int{3, 2, 1}},
		{name: "input order does not matter", input: []int{4, 9, 4, 9, 9, 4, 4}, want: []int{4, 9}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := sortedByFrequency(tt.input)
			// assert.Equal treats nil and []int{} as different, so an empty
			// want only checks that the result has no elements.
			if len(tt.want) == 0 {
				assert.Empty(t, got)
				return
			}
			assert.Equal(t, tt.want, got)
		})
	}
}
