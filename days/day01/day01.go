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

// Part1 returns the product of the three most frequent values.
func Part1(input string) int {
	r := ranked(input)
	return product(r[:3])
}

// Part2 returns the product of the three least frequent values.
func Part2(input string) int {
	r := ranked(input)
	return product(r[len(r)-3:])
}

// ranked parses the input and returns its distinct values, most frequent
// first. It panics on malformed input or fewer than 3 distinct values, which
// here means a bug, not a user error.
func ranked(input string) []int {
	values, err := parseIntegers(input)
	if err != nil {
		panic(err)
	}
	r := sortedByFrequency(values)
	if len(r) < 3 {
		panic(fmt.Sprintf("need at least 3 distinct values, got %d", len(r)))
	}
	return r
}

// product multiplies the values together. The product of none is 1.
func product(ns []int) int {
	p := 1
	for _, n := range ns {
		p *= n
	}
	return p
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
