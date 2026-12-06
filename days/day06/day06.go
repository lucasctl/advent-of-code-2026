// Package day06 solves Advent of Code 2026, day 6.
//
// Puzzle: https://adventofcode.com/2026/day/6
package day06

import (
	"fmt"
	"math"
	"strings"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

type Edges map[int]map[int]bool

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	edges := parseInput(input)
	seen := make(map[int]bool)
	current := getBoundaryNodes(parseInput(input))
	for _, node := range current {
		seen[node] = true
	}
	for len(current) > 0 {
		neighbors := make([]int, 0)
		for _, node := range current {
			seen[node] = true
			for neighbor := range edges[node] {
				if !seen[neighbor] {
					neighbors = append(neighbors, neighbor)
					seen[neighbor] = true
				}
			}
		}
		if len(neighbors) == 0 {
			return current[0]
		}
		current = neighbors
	}
	return -1
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) string {
	edges := parseInput(input)
	distancesA, distancesB, length := getDistancesFromCorners(edges)

	current := make([][]int, 0)
	for i := 1; i <= 3; i++ {
		current = append(current, getCoordinates(i, distancesA, distancesB, length))
	}

	required := [][]int{{47, 30}, {29, 59}, {56, 35}}
	point := getCoordinates(2026, distancesA, distancesB, length)
	converted := convertCoordinates(point, current, required)
	return fmt.Sprintf("%d,%d", converted.X, converted.Y)
}

func parseInput(input string) Edges {
	edges := make(Edges)
	for _, line := range aoc.Lines(input) {
		parts := strings.Split(strings.TrimSpace(line), "-")
		from := aoc.MustAtoi(strings.TrimSpace(parts[0]))
		if _, ok := edges[from]; !ok {
			edges[from] = make(map[int]bool)
		}
		for _, to := range strings.Split(parts[1], ",") {
			to := aoc.MustAtoi(strings.TrimSpace(to))
			if _, ok := edges[to]; !ok {
				edges[to] = make(map[int]bool)
			}
			edges[from][to] = true
			edges[to][from] = true
		}
	}
	return edges
}

func getBoundaryNodes(edges Edges) []int {
	boundary := make([]int, 0)
	for node := range edges {
		if len(edges[node]) <= 3 {
			boundary = append(boundary, node)
		}
	}
	return boundary
}

func distancesFrom(edges Edges, start int) map[int]int {
	distances := make(map[int]int)
	distances[start] = 0
	queue := []int{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		for neighbor := range edges[node] {
			if _, ok := distances[neighbor]; !ok {
				distances[neighbor] = distances[node] + 1
				queue = append(queue, neighbor)
			}
		}
	}
	return distances
}

func getCorners(edges Edges) []int {
	corners := make([]int, 0)
	for node := range edges {
		if len(edges[node]) == 2 {
			corners = append(corners, node)
		}
	}
	return corners
}

func getDistancesFromCorners(edges Edges) (map[int]int, map[int]int, int) {
	corners := getCorners(edges)
	distancesA := distancesFrom(edges, corners[0])
	shortestDistance := math.MaxInt
	var shortestPoint int
	for _, c := range corners[1:] {
		distanceFromA := distancesA[c]
		if distanceFromA < shortestDistance {
			shortestDistance = distanceFromA
			shortestPoint = c
		}
	}
	distancesB := distancesFrom(edges, shortestPoint)
	return distancesA, distancesB, shortestDistance
}

func getCoordinates(id int, distancesA map[int]int, distancesB map[int]int, length int) []int {
	fromA := distancesA[id]
	fromB := distancesB[id]
	y := (fromA + fromB - length) / 2
	x := fromA - y
	return []int{x, y}
}

/// Linear Algebra Solutions Generated with help of AI

func subtract(point, origin []int) []int {
	return []int{point[0] - origin[0], point[1] - origin[1]}
}

func solveLinearEquations(first, second, values []int) []int {
	denominator := first[0]*second[1] - first[1]*second[0]
	return []int{
		(values[0]*second[1] - first[1]*values[1]) / denominator,
		(first[0]*values[1] - values[0]*second[0]) / denominator,
	}
}

func convertCoordinates(point []int, current, required [][]int) aoc.Point {
	first := subtract(current[1], current[0])
	second := subtract(current[2], current[0])
	requiredFirst := subtract(required[1], required[0])
	requiredSecond := subtract(required[2], required[0])

	horizontal := solveLinearEquations(first, second, []int{requiredFirst[0], requiredSecond[0]})
	vertical := solveLinearEquations(first, second, []int{requiredFirst[1], requiredSecond[1]})
	relative := subtract(point, current[0])

	return aoc.Point{X: required[0][0] + horizontal[0]*relative[0] + horizontal[1]*relative[1], Y: required[0][1] + vertical[0]*relative[0] + vertical[1]*relative[1]}
}
