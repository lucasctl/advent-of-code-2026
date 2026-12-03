// Package day03 solves Advent of Code 2026, day 3.
//
// Puzzle: https://adventofcode.com/2026/day/3
package day03

import (
	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	grid := aoc.ParseGrid(input)
	count := 0
	for y := 0; y < grid.H; y++ {
		for x := 0; x < grid.W; x++ {
			count += countSquares(aoc.Point{x, y}, grid)
		}
	}
	return count
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	grid := aoc.ParseGrid(input)
	count := 0
	for y := 0; y < grid.H; y++ {
		for x := 0; x < grid.W; x++ {
			count += CountSquaresWithRotation(aoc.Point{x, y}, grid)
		}
	}
	return count
}

func countSquares(p aoc.Point, grid aoc.Grid) int {
	count := 0
	if !grid.In(p) || grid.At(p) != '#' {
		return 0
	}
	diagonal := p.Add(aoc.DownRight)

	for grid.In(diagonal) {
		if grid.At(diagonal) == '#' && grid.At(aoc.Point{p.X, diagonal.Y}) == '#' && grid.At(aoc.Point{diagonal.X, p.Y}) == '#' {
			count++
		}
		diagonal = diagonal.Add(aoc.DownRight)
	}
	return count
}

func isSquareInGrid(p0, vector aoc.Point, grid aoc.Grid) bool {
	if !grid.In(p0) || grid.At(p0) != '#' {
		return false
	}
	p1 := p0.Add(vector)
	p2 := p1.Add(aoc.Point{-vector.Y, vector.X})
	p3 := p0.Add(aoc.Point{-vector.Y, vector.X})
	return grid.In(p1) && grid.In(p2) && grid.In(p3) && grid.At(p1) == '#' && grid.At(p2) == '#' && grid.At(p3) == '#'
}

func CountSquaresWithRotation(p aoc.Point, grid aoc.Grid) int {
	count := 0

	if !grid.In(p) || grid.At(p) != '#' {
		return 0
	}

	for x := 1; x < grid.W; x++ {
		for y := 0; y < grid.H; y++ {
			if isSquareInGrid(p, aoc.Point{x, y}, grid) {
				count++
			}
		}
	}
	return count
}
