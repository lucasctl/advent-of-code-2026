// Package day05 solves Advent of Code 2026, day 5.
//
// Puzzle: https://adventofcode.com/2026/day/5
package day05

import (
	"math"
	"strconv"
	"strings"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const (
	// part1Rounds is how many times Part1 applies the operations.
	part1Rounds = 3
	// maxValue is the largest number Part2 keeps: anything with more than 4
	// digits is dropped.
	maxValue = 9999
	// unbounded lets Part2 run until nothing new turns up.
	unbounded = math.MaxInt
)

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	return sum(reachable(parseInput(input), part1Rounds, func(int) bool { return true }))
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	return sum(reachable(parseInput(input), unbounded, func(n int) bool { return 0 <= n && n <= maxValue }))
}

// reachable returns every number that can be made from 0 by applying the
// operations at most rounds times, counting only numbers that keep accepts. It
// stops early once a round finds nothing new.
func reachable(operations []operation, rounds int, keep func(int) bool) map[int]bool {
	seen := map[int]bool{0: true}
	frontier := []int{0}
	for range rounds {
		var next []int
		for _, n := range frontier {
			for _, op := range operations {
				if m := op.apply(n); keep(m) && !seen[m] {
					seen[m] = true
					next = append(next, m)
				}
			}
		}
		if len(next) == 0 {
			break
		}
		frontier = next
	}
	return seen
}

func sum(set map[int]bool) int {
	total := 0
	for n := range set {
		total += n
	}
	return total
}

type operation interface {
	apply(int) int
}

type operationAppend struct {
	value int
}

func (o operationAppend) apply(value int) int {
	return value*10 + o.value
}

type operationMultiply struct {
	value int
}

func (o operationMultiply) apply(value int) int {
	return value * o.value
}

type operationDivide struct {
	value int
}

func (o operationDivide) apply(value int) int {
	return value / o.value
}

type operationReplace struct {
	from int
	to   int
}

func (o operationReplace) apply(value int) int {
	replaced := strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(o.from), strconv.Itoa(o.to))
	return aoc.MustAtoi(replaced)
}

type operationOctal struct{}

func (o operationOctal) apply(value int) int {
	return aoc.MustAtoi(strconv.FormatInt(int64(value), 8))
}

type operationBackspace struct{}

func (o operationBackspace) apply(value int) int {
	return value / 10
}

func parseOperation(token string) operation {
	token = strings.Trim(token, "[]")

	switch token {
	case "bksp":
		return operationBackspace{}
	case "oct":
		return operationOctal{}
	}
	if rest, ok := strings.CutPrefix(token, "*"); ok {
		return operationMultiply{value: aoc.MustAtoi(rest)}
	}
	if rest, ok := strings.CutPrefix(token, "/"); ok {
		return operationDivide{value: aoc.MustAtoi(rest)}
	}
	if from, to, ok := strings.Cut(token, "->"); ok {
		return operationReplace{from: aoc.MustAtoi(from), to: aoc.MustAtoi(to)}
	}
	return operationAppend{value: aoc.MustAtoi(token)}
}

func parseInput(input string) []operation {
	tokens := strings.Fields(input)
	operations := make([]operation, len(tokens))
	for i, token := range tokens {
		operations[i] = parseOperation(token)
	}
	return operations
}
