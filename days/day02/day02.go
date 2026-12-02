// Package day02 solves Advent of Code 2026, day 2.
//
// Puzzle: https://adventofcode.com/2026/day/2
package day02

import (
	"fmt"
	"strings"
)

// colours lists the colour letters in their order on the wheel.
const colours = "roygbv"

// position returns the wheel position of colour letter c.
func position(c rune) int {
	i := strings.IndexRune(colours, c)
	if i < 0 {
		panic(fmt.Sprintf("day02: unknown colour %q", c))
	}
	return i
}

// distance is the number of steps forward from one position to another,
// always between 1 and len(colours).
func distance(from, to int) int {
	n := len(colours)
	return ((to-from-1)%n+n)%n + 1
}

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	current, total := 0, 0
	for _, c := range input {
		next := position(c)
		total += distance(current, next)
		current = next
	}
	return total
}

// countColours counts how often each wheel position appears in input.
func countColours(input string) map[int]int {
	counts := make(map[int]int)
	for _, c := range input {
		counts[position(c)]++
	}
	return counts
}

// preferredNext picks the remaining position farthest from current.
// Ties go to the lowest position.
func preferredNext(current int, counts map[int]int) int {
	best, bestDist := -1, -1
	for next := range len(colours) {
		if counts[next] == 0 {
			continue
		}
		if d := distance(current, next); d > bestDist {
			best, bestDist = next, d
		}
	}
	return best
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	counts := countColours(input)
	current, total := 0, 0
	for len(counts) > 0 {
		next := preferredNext(current, counts)
		total += distance(current, next)
		current = next
		counts[next]--
		if counts[next] == 0 {
			delete(counts, next)
		}
	}
	return total
}
