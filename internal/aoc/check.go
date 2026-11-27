package aoc

import "testing"

// Check runs part on input and compares the result with want. It skips when
// want is the zero value (answer not known yet) or input is empty (example
// not pasted yet), so a fresh day shows SKIP instead of FAIL. It works for
// int and string answers alike.
func Check[T comparable](tb testing.TB, part func(string) T, input string, want T) {
	tb.Helper()
	var zero T
	if want == zero {
		tb.Skip("answer not filled in yet")
		return
	}
	if input == "" {
		tb.Skip("input not filled in yet")
		return
	}
	if got := part(input); got != want {
		tb.Errorf("got %v, want %v", got, want)
	}
}
