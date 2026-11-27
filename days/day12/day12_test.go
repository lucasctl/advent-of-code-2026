package day12

import (
	"strings"
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const day = 12

// Paste the example from the puzzle page and its answers here. Tests skip
// while an answer is 0, so fill part2 in once you reach it.
var examples = []struct {
	name         string
	input        string
	part1, part2 int
}{
	{
		name: "example",
		input: `
`,
	},
}

// Your accepted answers. They keep the day honest when you refactor later.
// 0 means not solved yet, and the test skips.
const (
	answer1 = 0
	answer2 = 0
)

func TestPart1Example(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			aoc.Check(t, Part1, strings.TrimPrefix(ex.input, "\n"), ex.part1)
		})
	}
}

func TestPart2Example(t *testing.T) {
	for _, ex := range examples {
		t.Run(ex.name, func(t *testing.T) {
			aoc.Check(t, Part2, strings.TrimPrefix(ex.input, "\n"), ex.part2)
		})
	}
}

func TestPart1(t *testing.T) {
	aoc.Check(t, Part1, aoc.TestInput(t, day), answer1)
}

func TestPart2(t *testing.T) {
	aoc.Check(t, Part2, aoc.TestInput(t, day), answer2)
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
