package day03

import (
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
	"github.com/stretchr/testify/assert"
)

const day = 3

var example1 = `#..#
.##.
.##.
#..#
`

var example2 = `#.#.#
.....
#.#.#
.....
#.#.#`

var example3 = `#####
#####
#####
#####
#####`

var example4 = `#...#
.....
.....
.....
#...#`

var example5 = `.#...
....#
.....
#....
...#.`

var example6 = `..#..
.....
#...#
.....
..#..`

var example7 = `....#..
.......
#......
.......
......#
.......
..#....`

var example8 = `#..#..#
.......
.......
#..#..#
.......
.......
#..#..#`

var example8b = `..#....
....#..
.#....#
...#...
#....#.
..#....
....#..`

var example9 = `#.###
.##.#
##.##
.#.#.
.##.#`

var example10 = `#######
#######
#######
#######
#######
#######
#######`

var cases = []aoc.Case{
	{Part: 1, Input: example1, Want: 2},
	{Part: 1, Input: example2, Want: 5},
	{Part: 1, Input: example3, Want: 30},
	{Part: 2, Name: "one square 1", Input: example4, Want: 1},
	{Part: 2, Name: "one square 2", Input: example5, Want: 1},
	{Part: 2, Name: "one square 3", Input: example6, Want: 1},
	{Part: 2, Name: "one square 4", Input: example7, Want: 1},
	{Part: 2, Name: "six squares 1", Input: example8, Want: 6},
	{Part: 2, Name: "six squares 2", Input: example8b, Want: 6},
	{Part: 2, Name: "five squares", Input: example9, Want: 5},
	{Part: 2, Name: "196 squares", Input: example10, Want: 196},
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

func TestCountSquares(t *testing.T) {
	tests := []struct {
		name  string
		input string
		p     aoc.Point
		want  int
	}{
		{name: "edges", input: example1, p: aoc.Point{X: 0, Y: 0}, want: 1},
		{name: "inner", input: example1, p: aoc.Point{X: 1, Y: 1}, want: 1},
		{name: "multiple", input: example3, p: aoc.Point{X: 0, Y: 0}, want: 4},
		{name: "tee", input: example2, p: aoc.Point{X: 0, Y: 0}, want: 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			grid := aoc.ParseGrid(tt.input)
			got := countSquares(tt.p, grid)
			assert.Equal(t, tt.want, got)
		})
	}
}
