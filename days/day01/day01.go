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

// Part1 returns the product of the three most frequent values in the input.
// It panics on malformed input, which here means a bug, not a user error.
func Part1(input string) int {
	values, err := parseIntegers(input)
	if err != nil {
		panic(err)
	}
	ranked := sortedByFrequency(values)
	if len(ranked) < 3 {
		panic(fmt.Sprintf("need at least 3 distinct values, got %d", len(ranked)))
	}

	product := 1
	for _, n := range ranked[:3] {
		product *= n
	}
	return product
}

// Part2 is not solved yet.
func Part2(input string) int {
	return 0
}

// parseIntegers reads whitespace-separated integers.
func parseIntegers(input string) ([]int, error) {
	var values []int
	for field := range strings.FieldsSeq(input) {
		n, err := strconv.Atoi(field)
		if err != nil {
			return nil, fmt.Errorf("invalid integer %q: %w", field, err)
		}
		values = append(values, n)
	}
	return values, nil
}

// countFrequency maps each value to how many times it appears.
func countFrequency(values []int) map[int]int {
	freq := make(map[int]int)
	for _, v := range values {
		freq[v]++
	}
	return freq
}

// sortedByFrequency returns the distinct values, most frequent first. Ties
// are broken by the smaller value first, so the order is always the same.
func sortedByFrequency(values []int) []int {
	freq := countFrequency(values)
	keys := slices.Collect(maps.Keys(freq))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Or(
			cmp.Compare(freq[b], freq[a]),
			cmp.Compare(a, b),
		)
	})
	return keys
}
