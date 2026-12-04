// Package day04 solves Advent of Code 2026, day 4.
//
// Puzzle: https://adventofcode.com/2026/day/4
package day04

import (
	"strings"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

// Part1 sums the minimum number of instructions over every line.
func Part1(input string) int {
	total := 0
	for _, line := range aoc.Lines(input) {
		total += minPeriod(line)
	}
	return total
}

// Part2 returns the minimum number of instructions for all lines joined,
// with whitespace removed.
func Part2(input string) int {
	return minPeriod(strings.Join(strings.Fields(input), ""))
}

// minPeriod returns the smallest n for which s has period n, treating '?'
// as a wildcard.
func minPeriod(s string) int {
	for n := 1; n <= len(s); n++ {
		if hasPeriod(s, n) {
			return n
		}
	}
	// Unreachable for non-empty s: every string has period len(s).
	return len(s)
}

// hasPeriod reports whether every column s[i], s[i+n], s[i+2n], ... holds at
// most one distinct non-'?' byte.
func hasPeriod(s string, n int) bool {
	for i := range n {
		var seen byte
		for j := i; j < len(s); j += n {
			c := s[j]
			if c == '?' {
				continue
			}
			if seen != 0 && c != seen {
				return false
			}
			seen = c
		}
	}
	return true
}
