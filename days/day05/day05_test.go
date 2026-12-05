package day05

import (
	"testing"

	"github.com/lucasctl/advent-of-code-2026/internal/aoc"
	"github.com/stretchr/testify/assert"
)

const day = 5

// Paste the example from the puzzle page here. The leading newline is
// stripped, so the text starts on its own line. Delete the nolint line once a
// row below uses it.
//
//nolint:unused // only the commented rows below use it so far
var example = "[9] [*9] [/2] [1->9] [oct] [bksp]"

// One row per check. A part with no row is not checked, so fill them in as you
// go: example rows while you work, a real row once the site accepts your
// answer. 0 (or "") is a real answer, not a placeholder. Want takes an int or
// a string, whatever the part returns.
//
// Real rows read inputs/day05.txt and skip when it is missing, as in CI.
// Give a row a Name to tell two apart, e.g. a second example.
var cases = []aoc.Case{
	{Part: 1, Input: example, Want: 4268},
	{Part: 2, Input: example, Want: 35332647},
}

func TestDay(t *testing.T) {
	aoc.Run(t, day, Part1, Part2, cases)
}

func BenchmarkPart1(b *testing.B) {
	input := aoc.TestInput(b, day)
	for b.Loop() {
		Part1(input)
	}
}

func BenchmarkPart2(b *testing.B) {
	input := aoc.TestInput(b, day)
	for b.Loop() {
		Part2(input)
	}
}

func TestApply(t *testing.T) {
	tests := []struct {
		name      string
		operation operation
		value     int
		want      int
	}{
		{name: "append-zero", operation: operationAppend{value: 0}, value: 0, want: 0},
		{name: "append-one", operation: operationAppend{value: 1}, value: 1, want: 11},
		{name: "multiply", operation: operationMultiply{value: 2}, value: 3, want: 6},
		{name: "divide", operation: operationDivide{value: 2}, value: 4, want: 2},
		{name: "replace", operation: operationReplace{old: 1, new: 2}, value: 12341234, want: 22342234},
		{name: "octal-123", operation: operationOctal{}, value: 123, want: 173},
		{name: "octal-173", operation: operationOctal{}, value: 173, want: 255},
		{name: "backspace-zero", operation: operationBackspace{}, value: 0, want: 0},
		{name: "backspace-one", operation: operationBackspace{}, value: 1, want: 0},
		{name: "backspace-two", operation: operationBackspace{}, value: 12, want: 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := test.operation.apply(test.value)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestParseOperation(t *testing.T) {
	tests := []struct {
		name      string
		operation string
		want      operation
	}{
		{name: "append", operation: "[123]", want: operationAppend{value: 123}},
		{name: "multiply", operation: "[*234]", want: operationMultiply{value: 234}},
		{name: "divide", operation: "[/234]", want: operationDivide{value: 234}},
		{name: "replace", operation: "[12->92]", want: operationReplace{old: 12, new: 92}},
		{name: "octal", operation: "[oct]", want: operationOctal{}},
		{name: "backspace", operation: "[bksp]", want: operationBackspace{}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseOperation(test.operation)
			assert.Equal(t, test.want, got)
		})
	}
}

func TestParseInput(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  []operation
	}{
		{name: "single", input: "[123]", want: []operation{operationAppend{value: 123}}},
		{name: "multiple", input: "[123] [*234] [/234] [12->92] [oct] [bksp]", want: []operation{operationAppend{value: 123}, operationMultiply{value: 234}, operationDivide{value: 234}, operationReplace{old: 12, new: 92}, operationOctal{}, operationBackspace{}}},
		{name: "example", input: example, want: []operation{operationAppend{value: 9}, operationMultiply{value: 9}, operationDivide{value: 2}, operationReplace{old: 1, new: 9}, operationOctal{}, operationBackspace{}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got := parseInput(test.input)
			assert.Equal(t, test.want, got)
		})
	}
}
