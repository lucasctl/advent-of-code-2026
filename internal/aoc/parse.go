package aoc

import (
	"regexp"
	"strconv"
	"strings"
)

// Lines splits input into lines. It drops the final newline (inputs always
// end with one) and any \r, so Windows line endings behave too.
func Lines(s string) []string {
	s = strings.ReplaceAll(s, "\r", "")
	s = strings.TrimSuffix(s, "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n")
}

// Blocks splits input on blank lines, for puzzles whose input comes in
// sections. Each block keeps its inner newlines but loses the trailing ones.
func Blocks(s string) []string {
	s = strings.TrimRight(strings.ReplaceAll(s, "\r", ""), "\n")
	if s == "" {
		return nil
	}
	return strings.Split(s, "\n\n")
}

var intRe = regexp.MustCompile(`-?\d+`)

// Ints pulls every integer out of s, in order, ignoring everything else.
// "x=-3, y=12" gives [-3 12]. A dash right after a digit is read as a range
// separator, not a minus sign, so "10-14" gives [10 14].
func Ints(s string) []int {
	locs := intRe.FindAllStringIndex(s, -1)
	out := make([]int, len(locs))
	for i, loc := range locs {
		start := loc[0]
		if s[start] == '-' && start > 0 && s[start-1] >= '0' && s[start-1] <= '9' {
			start++
		}
		out[i] = MustAtoi(s[start:loc[1]])
	}
	return out
}

// MustAtoi parses a (space-trimmed) int and panics if it can't. Inputs are
// trusted, so a panic here means the parser is wrong, not the data.
func MustAtoi(s string) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		panic(err)
	}
	return n
}
