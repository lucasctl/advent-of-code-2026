// Package day03 solves Advent of Code 2026, day 3.
//
// Puzzle: https://adventofcode.com/2026/day/3
package day03

import (
	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

// Part1 solves the first half of the puzzle.
func Part1(input string) int { return sum(input, countSquares) }

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int { return sum(input, countRotated) }

// sum adds up count over every cell of the grid.
func sum(input string, count func(aoc.Point, aoc.Grid) int) int {
	grid := aoc.ParseGrid(input)
	total := 0
	for y := range grid.H {
		for x := range grid.W {
			total += count(aoc.Point{X: x, Y: y}, grid)
		}
	}
	return total
}

// filled reports whether p is inside the grid and holds a '#'.
func filled(p aoc.Point, grid aoc.Grid) bool { return grid.In(p) && grid.At(p) == '#' }

func countSquares(p aoc.Point, grid aoc.Grid) int {
	if !filled(p, grid) {
		return 0
	}
	count := 0
	for d := p.Add(aoc.DownRight); grid.In(d); d = d.Add(aoc.DownRight) {
		if filled(d, grid) && filled(aoc.Point{X: p.X, Y: d.Y}, grid) && filled(aoc.Point{X: d.X, Y: p.Y}, grid) {
			count++
		}
	}
	return count
}

func countRotated(p aoc.Point, grid aoc.Grid) int {
	if !filled(p, grid) {
		return 0
	}
	count := 0
	for x := 1; x < grid.W; x++ {
		for y := range grid.H {
			if isSquare(p, aoc.Point{X: x, Y: y}, grid) {
				count++
			}
		}
	}
	return count
}

func isSquare(p0, vector aoc.Point, grid aoc.Grid) bool {
	side := aoc.Point{X: -vector.Y, Y: vector.X}
	p1 := p0.Add(vector)
	return filled(p0, grid) && filled(p1, grid) && filled(p1.Add(side), grid) && filled(p0.Add(side), grid)
}
