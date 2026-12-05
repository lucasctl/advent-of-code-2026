// Package day05 solves Advent of Code 2026, day 5.
//
// Puzzle: https://adventofcode.com/2026/day/5
package day05

import (
	"strconv"
	"strings"
)

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	seen := map[int]bool{0: true}
	operations := parseInput(input)
	total := 0
	for range 3 {
		newlySeen := map[int]bool{}
		for k := range seen {
			for _, operation := range operations {
				newlySeen[operation.apply(k)] = true
			}
		}
		for k := range newlySeen {
			seen[k] = true
		}
	}
	for k := range seen {
		total += k
	}
	return total
}

// maxValue is the largest number Part2 keeps: anything with more than 4 digits
// is dropped.
const maxValue = 9999

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	seen := map[int]bool{0: true}
	operations := parseInput(input)
	total := 0
	for {
		newlySeen := map[int]bool{}
		for k := range seen {
			for _, operation := range operations {
				next := operation.apply(k)
				if next >= 0 && next <= maxValue {
					newlySeen[next] = true
				}
			}
		}
		added := false
		for k := range newlySeen {
			if !seen[k] {
				seen[k] = true
				added = true
			}
		}
		if !added {
			break
		}
	}
	for k := range seen {
		total += k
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
	old int
	new int
}

func (o operationReplace) apply(value int) int {
	valueString := strconv.Itoa(value)
	newValue, _ := strconv.Atoi(strings.ReplaceAll(valueString, strconv.Itoa(o.old), strconv.Itoa(o.new)))
	return newValue
}

type operationOctal struct{}

func (o operationOctal) apply(value int) int {
	quotient := value
	result := 0
	place := 1
	for quotient > 0 {
		remainder := quotient % 8
		quotient /= 8
		result += remainder * place
		place *= 10
	}
	return result
}

type operationBackspace struct{}

func (o operationBackspace) apply(value int) int {
	return value / 10
}

func parseOperation(operation string) operation {
	operation = strings.Trim(operation, "[]")

	if operation == "bksp" {
		return operationBackspace{}
	} else if operation == "oct" {
		return operationOctal{}
	} else if strings.HasPrefix(operation, "*") {
		multiplier, err := strconv.Atoi(operation[1:])
		if err != nil {
			panic(err)
		}
		return operationMultiply{value: multiplier}
	} else if strings.HasPrefix(operation, "/") {
		divisor, err := strconv.Atoi(operation[1:])
		if err != nil {
			panic(err)
		}
		return operationDivide{value: divisor}
	} else if strings.Contains(operation, "->") {
		parts := strings.Split(operation, "->")
		old, err := strconv.Atoi(parts[0])
		if err != nil {
			panic(err)
		}
		new, err := strconv.Atoi(parts[1])
		if err != nil {
			panic(err)
		}
		return operationReplace{old: old, new: new}
	} else {
		value, err := strconv.Atoi(operation)
		if err != nil {
			panic(err)
		}
		return operationAppend{value: value}
	}
}

func parseInput(input string) []operation {
	operations := []operation{}
	for _, operation := range strings.Split(strings.TrimSuffix(input, "\n"), " ") {
		operations = append(operations, parseOperation(operation))
	}
	return operations
}
