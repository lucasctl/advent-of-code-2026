// Package day01 solves Advent of Code 2026, day 1.
//
// Puzzle: https://adventofcode.com/2026/day/1
package day01

import (
	"cmp"
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	parsed, err := parseIntegers(input)
	if err != nil {
		panic("unexpected error")
	}
	top3 := sortedByFrequency(parsed)[:3]
	product := 1

	for _, n := range top3 {
		product *= n
	}
	return product
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	return 0
}

func parseIntegers(input string) ([]int, error) {
	values := make([]int, 0)

	for line := range strings.FieldsSeq(input) {
		converted, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q, %w", line, err)
		}
		values = append(values, converted)
	}
	return values, nil
}

func countFrequency(values []int) map[int]int {
	freq := make(map[int]int)
	for _, v := range values {
		freq[v]++
	}
	return freq
}

func sortedByFrequency(values []int) []int {
	freq := countFrequency(values)
	keys := slices.Collect(maps.Keys(freq))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(freq[b], freq[a])
	})
	return keys
}
