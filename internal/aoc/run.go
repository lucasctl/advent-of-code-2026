package aoc

import (
	"fmt"
	"strings"
	"testing"
)

// Case is one row of a day's test table: an input and the answer one part
// should give for it.
type Case struct {
	Part  int    // 1 or 2
	Name  string // optional; defaults to "example", or "real" when Real is set
	Input string // example text; one leading newline is stripped; ignored when Real is set
	Real  bool   // use the day's real input via TestInput; skips when it is missing
	Want  any    // the expected answer, an int or a string like the part returns; must not be nil
}

// Run runs every row of cases as a subtest named "part1/example",
// "part2/real" and so on. p1 and p2 are the day's parts, which may return
// any type, since answers are compared as printed text. A part with no rows
// is not checked at all, and a Want of 0 or "" is a real answer.
func Run[A, B any](t *testing.T, day int, p1 func(string) A, p2 func(string) B, cases []Case) {
	t.Helper()
	for _, c := range cases {
		t.Run(caseName(c), func(t *testing.T) {
			t.Helper()
			runCase(t, day, c, p1, p2)
		})
	}
}

func caseName(c Case) string {
	name := c.Name
	if name == "" {
		name = "example"
		if c.Real {
			name = "real"
		}
	}
	return fmt.Sprintf("part%d/%s", c.Part, name)
}

func runCase[A, B any](tb testing.TB, day int, c Case, p1 func(string) A, p2 func(string) B) {
	tb.Helper()
	if c.Part != 1 && c.Part != 2 {
		tb.Errorf("Part is %d, want 1 or 2", c.Part)
		return
	}
	if c.Want == nil {
		tb.Errorf("Want is not set, give this row the expected answer or remove it")
		return
	}
	var input string
	if c.Real {
		input = TestInput(tb, day)
	} else {
		input = strings.TrimPrefix(c.Input, "\n")
		if input == "" {
			tb.Skip("input not filled in yet")
			return
		}
	}
	var got any
	if c.Part == 1 {
		got = p1(input)
	} else {
		got = p2(input)
	}
	if g, w := fmt.Sprint(got), fmt.Sprint(c.Want); g != w {
		tb.Errorf("got %s, want %s", g, w)
	}
}
