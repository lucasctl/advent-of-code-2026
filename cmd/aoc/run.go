package main

import (
	"fmt"
	"io"
	"time"

	"github.com/lucasctl/advent-of-code-2026/days"
	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
)

// runDay reads the day's input and prints the answer and time for each part.
// part 0 means both.
func runDay(w io.Writer, table map[int]days.Solution, day, part int) error {
	sol, ok := table[day]
	if !ok {
		return fmt.Errorf("day %d is not registered in days/days.go", day)
	}
	input, err := aoc.ReadInput(day)
	if err != nil {
		return err
	}
	for i, fn := range []func(string) any{sol.Part1, sol.Part2} {
		if part != 0 && part != i+1 {
			continue
		}
		start := time.Now()
		answer := fn(input)
		elapsed := time.Since(start)
		fmt.Fprintf(w, "Day %02d · Part %d: %v  (%s)\n", day, i+1, answer, elapsed.Round(time.Microsecond))
	}
	return nil
}
