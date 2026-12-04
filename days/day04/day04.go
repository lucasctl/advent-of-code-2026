// Package day04 solves Advent of Code 2026, day 4.
//
// Puzzle: https://adventofcode.com/2026/day/4
package day04

import (
	"strings"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	total := 0
	for _, line := range aoc.Lines(input) {
		total += minInstructions(line)
	}
	return total
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	combined := strings.ReplaceAll(strings.Join(aoc.Lines(input), ""), " ", "")
	return minInstructions(combined)
}

func minInstructions(input string) int {
	for i := 1; i <= len(input); i++ {
		if possibleWithNInstructions(input, i) {
			return i
		}
	}
	return len(input)
}

func possibleWithNInstructions(input string, n int) bool {
	if len(input) < n {
		return false
	}
	for i := range n {
		values := make(map[byte]bool)
		values[input[i]] = true
		for j := i + n; j < len(input); j += n {
			values[input[j]] = true
		}
		delete(values, '?')
		if len(values) > 1 {
			return false
		}
	}
	return true
}
