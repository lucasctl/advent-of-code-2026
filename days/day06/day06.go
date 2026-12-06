// Package day06 solves Advent of Code 2026, day 6.
//
// Puzzle: https://adventofcode.com/2026/day/6
package day06

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

const (
	// maxBoundaryDegree is the most neighbours a node on the outer edge has.
	maxBoundaryDegree = 3
	// cornerDegree is the number of neighbours a corner node has.
	cornerDegree = 2
	// targetID is the node whose position Part2 asks for.
	targetID = 2026
)

// targets are the known positions of nodes 1, 2 and 3 on the target map.
var targets = [3]aoc.Point{{X: 47, Y: 30}, {X: 29, Y: 59}, {X: 56, Y: 35}}

// Edges is an undirected graph: Edges[a][b] is true when a and b are linked.
type Edges map[int]map[int]bool

// link joins a and b in both directions.
func (e Edges) link(a, b int) {
	for _, pair := range [][2]int{{a, b}, {b, a}} {
		from, to := pair[0], pair[1]
		if e[from] == nil {
			e[from] = make(map[int]bool)
		}
		e[from][to] = true
	}
}

// Part1 solves the first half of the puzzle.
func Part1(input string) int {
	return innermostNode(parseInput(input))
}

// Part2 solves the second half, unlocked after Part1 is accepted.
func Part2(input string) string {
	f := newFrame(parseInput(input))

	var anchors [3]aoc.Point
	for i := range anchors {
		anchors[i] = f.coordinates(i + 1)
	}

	p := convertCoordinates(f.coordinates(targetID), anchors, targets)
	return fmt.Sprintf("%d,%d", p.X, p.Y)
}

// parseInput reads lines like "6-9,8", meaning node 6 is linked to 9 and 8.
func parseInput(input string) Edges {
	edges := make(Edges)
	for _, line := range aoc.Lines(input) {
		nums := aoc.Ints(line)
		for _, to := range nums[1:] {
			edges.link(nums[0], to)
		}
	}
	return edges
}

// nodesWithDegree returns, in ascending order, the nodes whose neighbour count
// satisfies keep.
func nodesWithDegree(edges Edges, keep func(degree int) bool) []int {
	var nodes []int
	for node, neighbors := range edges {
		if keep(len(neighbors)) {
			nodes = append(nodes, node)
		}
	}
	slices.Sort(nodes)
	return nodes
}

func boundaryNodes(edges Edges) []int {
	return nodesWithDegree(edges, func(degree int) bool { return degree <= maxBoundaryDegree })
}

func cornerNodes(edges Edges) []int {
	return nodesWithDegree(edges, func(degree int) bool { return degree == cornerDegree })
}

// innermostNode walks inwards from the boundary one layer at a time and returns
// a node from the last layer. It returns -1 when there is no boundary.
func innermostNode(edges Edges) int {
	layer := boundaryNodes(edges)
	seen := make(map[int]bool, len(edges))
	for _, node := range layer {
		seen[node] = true
	}
	for len(layer) > 0 {
		var next []int
		for _, node := range layer {
			for neighbor := range edges[node] {
				if !seen[neighbor] {
					seen[neighbor] = true
					next = append(next, neighbor)
				}
			}
		}
		if len(next) == 0 {
			return layer[0]
		}
		layer = next
	}
	return -1
}

// distancesFrom returns the number of steps from start to every reachable node.
func distancesFrom(edges Edges, start int) map[int]int {
	distances := map[int]int{start: 0}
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

// frame places every node on a coordinate system. Its axes run from a corner A
// to the corner B nearest to it, which is side steps away.
type frame struct {
	fromA, fromB map[int]int
	side         int
}

func newFrame(edges Edges) frame {
	corners := cornerNodes(edges)
	fromA := distancesFrom(edges, corners[0])
	nearest := slices.MinFunc(corners[1:], func(a, b int) int {
		return cmp.Compare(fromA[a], fromA[b])
	})
	return frame{
		fromA: fromA,
		fromB: distancesFrom(edges, nearest),
		side:  fromA[nearest],
	}
}

// coordinates returns where node id sits in the frame.
func (f frame) coordinates(id int) aoc.Point {
	y := (f.fromA[id] + f.fromB[id] - f.side) / 2
	return aoc.Point{X: f.fromA[id] - y, Y: y}
}

// Linear algebra solutions generated with help of AI.

func sub(p, origin aoc.Point) aoc.Point {
	return aoc.Point{X: p.X - origin.X, Y: p.Y - origin.Y}
}

// solveRow solves a*first.X + b*first.Y = v0 and a*second.X + b*second.Y = v1
// for a and b.
func solveRow(first, second aoc.Point, v0, v1 int) (a, b int) {
	denominator := first.X*second.Y - first.Y*second.X
	a = (v0*second.Y - first.Y*v1) / denominator
	b = (first.X*v1 - v0*second.X) / denominator
	return a, b
}

// convertCoordinates maps p from the system where anchors sit to the one where
// they sit at the matching positions in required.
func convertCoordinates(p aoc.Point, anchors, required [3]aoc.Point) aoc.Point {
	first, second := sub(anchors[1], anchors[0]), sub(anchors[2], anchors[0])
	wantFirst, wantSecond := sub(required[1], required[0]), sub(required[2], required[0])

	xa, xb := solveRow(first, second, wantFirst.X, wantSecond.X)
	ya, yb := solveRow(first, second, wantFirst.Y, wantSecond.Y)
	rel := sub(p, anchors[0])

	return aoc.Point{
		X: required[0].X + xa*rel.X + xb*rel.Y,
		Y: required[0].Y + ya*rel.X + yb*rel.Y,
	}
}
