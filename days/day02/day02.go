// Package day02 solves Advent of Code 2026, day 2.
//
// Puzzle: https://adventofcode.com/2026/day/2
package day02

// Constant with mapping of letters to numbers
var letterToNumber = map[string]int{
	"r": 0,
	"o": 1,
	"y": 2,
	"g": 3,
	"b": 4,
	"v": 5,
}

func distance(from int, to int) int {
	return ((to-from-1)%6+6)%6 + 1
}

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	current := 0
	totalDistance := 0
	for _, letter := range input {
		next := letterToNumber[string(letter)]
		distance := distance(current, next)
		current = next
		totalDistance += distance
	}
	return totalDistance
}

func getFrequency(input string) map[int]int {
	frequency := make(map[int]int)
	for _, letter := range input {
		frequency[letterToNumber[string(letter)]]++
	}
	return frequency
}

func preferredNext(current int, frequency map[int]int) int {
	maxDistance := -1
	preferredNext := -1
	for _, next := range letterToNumber {
		if frequency[next] > 0 {
			dist := distance(current, next)
			if dist > maxDistance {
				maxDistance = dist
				preferredNext = next
			}
		}
	}
	return preferredNext
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) int {
	frequency := getFrequency(input)
	current := 0
	totalDistance := 0
	for len(frequency) > 0 {
		next := preferredNext(current, frequency)
		distance := distance(current, next)
		current = next
		totalDistance += distance
		frequency[next]--
		if frequency[next] == 0 {
			delete(frequency, next)
		}
	}
	return totalDistance
}
