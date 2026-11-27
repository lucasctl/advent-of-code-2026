// Package days wires every day's solution into one table for the aoc command.
package days

import (
	"github.com/lucasctl/advent-of-code-2026/days/day01"
	"github.com/lucasctl/advent-of-code-2026/days/day02"
	"github.com/lucasctl/advent-of-code-2026/days/day03"
	"github.com/lucasctl/advent-of-code-2026/days/day04"
	"github.com/lucasctl/advent-of-code-2026/days/day05"
	"github.com/lucasctl/advent-of-code-2026/days/day06"
	"github.com/lucasctl/advent-of-code-2026/days/day07"
	"github.com/lucasctl/advent-of-code-2026/days/day08"
	"github.com/lucasctl/advent-of-code-2026/days/day09"
	"github.com/lucasctl/advent-of-code-2026/days/day10"
	"github.com/lucasctl/advent-of-code-2026/days/day11"
	"github.com/lucasctl/advent-of-code-2026/days/day12"
)

// Solution is one day's two parts. Answers are any so a day can return a
// string when the puzzle asks for one (say, letters drawn on a grid).
type Solution struct {
	Part1, Part2 func(string) any
}

// Wrap adapts a day's typed Part1 and Part2 into a Solution.
func Wrap[A, B any](p1 func(string) A, p2 func(string) B) Solution {
	return Solution{
		Part1: func(s string) any { return p1(s) },
		Part2: func(s string) any { return p2(s) },
	}
}

// All maps day number to solution.
var All = map[int]Solution{
	1:  Wrap(day01.Part1, day01.Part2),
	2:  Wrap(day02.Part1, day02.Part2),
	3:  Wrap(day03.Part1, day03.Part2),
	4:  Wrap(day04.Part1, day04.Part2),
	5:  Wrap(day05.Part1, day05.Part2),
	6:  Wrap(day06.Part1, day06.Part2),
	7:  Wrap(day07.Part1, day07.Part2),
	8:  Wrap(day08.Part1, day08.Part2),
	9:  Wrap(day09.Part1, day09.Part2),
	10: Wrap(day10.Part1, day10.Part2),
	11: Wrap(day11.Part1, day11.Part2),
	12: Wrap(day12.Part1, day12.Part2),
}
