package day06

import (
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
	"github.com/stretchr/testify/assert"
)

const day = 6

// Paste the example from the puzzle page here. The leading newline is
// stripped, so the text starts on its own line. Delete the nolint line once a
// row below uses it.
//
//nolint:unused // only the commented rows below use it so far
var example = `7-8
6-9,8
1-4,6
5-7,6,2
9-2,4
3-1
8-3
`

// One row per check. A part with no row is not checked, so fill them in as you
// go: example rows while you work, a real row once the site accepts your
// answer. 0 (or "") is a real answer, not a placeholder. Want takes an int or
// a string, whatever the part returns.
//
// Real rows read inputs/day06.txt and skip when it is missing, as in CI.
// Give a row a Name to tell two apart, e.g. a second example.
var cases = []aoc.Case{
	{Part: 1, Input: example, Want: 6},
	{Part: 2, Input: example, Want: "25,37"},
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

func TestParseInput(t *testing.T) {
	assert.Equal(t, Edges{
		1: {3: true, 4: true, 6: true},
		2: {5: true, 9: true},
		3: {1: true, 8: true},
		4: {1: true, 9: true},
		5: {7: true, 6: true, 2: true},
		6: {1: true, 5: true, 9: true, 8: true},
		7: {8: true, 5: true},
		8: {3: true, 6: true, 7: true},
		9: {2: true, 4: true, 6: true},
	}, parseInput(example))
}

func TestGetBoundaryNodes(t *testing.T) {
	assert.ElementsMatch(t, []int{1, 2, 3, 4, 5, 7, 8, 9}, getBoundaryNodes(parseInput(example)))
}

func TestDistancesFrom(t *testing.T) {
	assert.Equal(t, map[int]int{
		1: 0,
		3: 1,
		4: 1,
		6: 1,
		2: 3,
		5: 2,
		7: 3,
		8: 2,
		9: 2,
	}, distancesFrom(parseInput(example), 1))
}

func TestGetCorners(t *testing.T) {
	assert.ElementsMatch(t, []int{4, 2, 3, 7}, getCorners(parseInput(example)))
}

func TestGetCoordinates(t *testing.T) {
	assert.Equal(t, []int{2, 0}, getCoordinates(3, map[int]int{0: 0, 1: 1, 2: 1, 3: 2}, map[int]int{1: 0, 2: 1, 3: 1, 4: 2}, 3))
}

func TestGetDistancesFromCorners(t *testing.T) {
	_, _, shortestDistance := getDistancesFromCorners(parseInput(example))
	assert.Equal(t, 2, shortestDistance)
}
