package aoc

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// stopped is what fakeTB panics with to mimic Skip and Fatal ending the test.
type stopped struct{}

// fakeTB records what runCase does without stopping the real test.
type fakeTB struct {
	testing.TB
	skipped string
	errors  []string
}

func (f *fakeTB) Helper() {}
func (f *fakeTB) Skip(args ...any) {
	f.skipped = fmt.Sprint(args...)
	panic(stopped{})
}

func (f *fakeTB) Fatal(args ...any) {
	f.errors = append(f.errors, fmt.Sprint(args...))
	panic(stopped{})
}
func (f *fakeTB) Errorf(s string, a ...any) { f.errors = append(f.errors, fmt.Sprintf(s, a...)) }

// exec runs fn against a fresh fakeTB, absorbing the panic that stands in for
// runtime.Goexit.
func exec(fn func(tb testing.TB)) *fakeTB {
	f := &fakeTB{}
	func() {
		defer func() {
			if r := recover(); r != nil {
				if _, ok := r.(stopped); !ok {
					panic(r)
				}
			}
		}()
		fn(f)
	}()
	return f
}

func double(s string) int    { return 2 * len(s) }
func shout(s string) string  { return strings.ToUpper(s) + "!" }
func zero(string) int        { return 0 }
func neverCalled(string) int { panic("part must not run") }

func runOne(c Case, p1 func(string) int, p2 func(string) string) *fakeTB {
	return exec(func(tb testing.TB) { runCase(tb, 99, c, p1, p2) })
}

func TestRunCasePasses(t *testing.T) {
	f := runOne(Case{Part: 1, Input: "\nabc", Want: 6}, double, shout)
	if f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
}

func TestRunCaseStripsOnlyLeadingNewline(t *testing.T) {
	// "\nabc\n" becomes "abc\n", so the length is 4.
	f := runOne(Case{Part: 1, Input: "\nabc\n", Want: 8}, double, shout)
	if f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
}

func TestRunCaseZeroWantIsChecked(t *testing.T) {
	if f := runOne(Case{Part: 1, Input: "x", Want: 0}, zero, shout); f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("matching zero: skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
	if f := runOne(Case{Part: 1, Input: "x", Want: 0}, double, shout); len(f.errors) != 1 {
		t.Errorf("part returns 2, want 0: errors = %v, want one", f.errors)
	}
}

func TestRunCaseStringAnswers(t *testing.T) {
	if f := runOne(Case{Part: 2, Input: "hi", Want: "HI!"}, double, shout); f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
	if f := runOne(Case{Part: 2, Input: "hi", Want: "nope"}, double, shout); len(f.errors) != 1 {
		t.Errorf("errors = %v, want one", f.errors)
	}
	// A string part with an empty-string want is checked too.
	empty := func(string) string { return "" }
	if f := runOne(Case{Part: 2, Input: "x", Want: ""}, double, empty); f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("empty string want: skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
}

func TestRunCaseWrongAnswerMessage(t *testing.T) {
	f := runOne(Case{Part: 1, Input: "abc", Want: 7}, double, shout)
	if len(f.errors) != 1 || !strings.Contains(f.errors[0], "got 6") || !strings.Contains(f.errors[0], "want 7") {
		t.Errorf("errors = %v, want one saying got 6, want 7", f.errors)
	}
}

func TestRunCaseNilWantIsError(t *testing.T) {
	f := runOne(Case{Part: 1, Input: "abc"}, neverCalled, shout)
	if len(f.errors) != 1 || !strings.Contains(f.errors[0], "Want") {
		t.Errorf("errors = %v, want one mentioning Want", f.errors)
	}
}

func TestRunCaseBadPartIsError(t *testing.T) {
	for _, part := range []int{0, 3, -1} {
		f := runOne(Case{Part: part, Input: "abc", Want: 1}, neverCalled, shout)
		if len(f.errors) != 1 || !strings.Contains(f.errors[0], "Part") {
			t.Errorf("Part %d: errors = %v, want one mentioning Part", part, f.errors)
		}
	}
}

func TestRunCaseEmptyInputSkips(t *testing.T) {
	f := runOne(Case{Part: 1, Input: "", Want: 5}, neverCalled, shout)
	if !strings.Contains(f.skipped, "input not filled in yet") || len(f.errors) != 0 {
		t.Errorf("skipped=%q errors=%v, want skip", f.skipped, f.errors)
	}
	// A lone newline is also empty once the leading one is stripped.
	f = runOne(Case{Part: 1, Input: "\n", Want: 5}, neverCalled, shout)
	if f.skipped == "" {
		t.Error("input of just a newline did not skip")
	}
}

func TestRunCaseRealSkipsWithoutInput(t *testing.T) {
	f := runOne(Case{Part: 1, Real: true, Want: 5}, neverCalled, shout) // day 99 has no input
	if f.skipped == "" || len(f.errors) != 0 {
		t.Errorf("skipped=%q errors=%v, want skip", f.skipped, f.errors)
	}
}

func TestRunCaseRealUsesInputFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "inputs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inputs", "day05.txt"), []byte("synthetic"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)

	run := func(c Case) *fakeTB {
		return exec(func(tb testing.TB) { runCase(tb, 5, c, double, shout) })
	}
	// Input is ignored when Real is set, and the file is not trimmed.
	if f := run(Case{Part: 1, Real: true, Input: "ignored", Want: 18}); f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
	if f := run(Case{Part: 2, Real: true, Want: "SYNTHETIC!"}); f.skipped != "" || len(f.errors) != 0 {
		t.Errorf("part 2: skipped=%q errors=%v, want neither", f.skipped, f.errors)
	}
	if f := run(Case{Part: 1, Real: true, Want: 1}); len(f.errors) != 1 {
		t.Errorf("wrong real answer: errors = %v, want one", f.errors)
	}
}

func TestCaseName(t *testing.T) {
	tests := []struct {
		c    Case
		want string
	}{
		{Case{Part: 1}, "part1/example"},
		{Case{Part: 2}, "part2/example"},
		{Case{Part: 1, Real: true}, "part1/real"},
		{Case{Part: 2, Name: "edge case"}, "part2/edge case"},
		{Case{Part: 1, Real: true, Name: "mine"}, "part1/mine"},
	}
	for _, tt := range tests {
		if got := caseName(tt.c); got != tt.want {
			t.Errorf("caseName(%+v) = %q, want %q", tt.c, got, tt.want)
		}
	}
}

func TestRunMakesOneSubtestPerRow(t *testing.T) {
	var ran []string
	p1 := func(s string) int { ran = append(ran, "p1:"+s); return len(s) }
	p2 := func(s string) string { ran = append(ran, "p2:"+s); return s }
	Run(t, 99, p1, p2, []Case{
		{Part: 1, Input: "\nab", Want: 2},
		{Part: 1, Input: "cde", Want: 3}, // same default name, t.Run dedupes
		{Part: 2, Name: "echo", Input: "x", Want: "x"},
		{Part: 2, Input: "", Want: "x"}, // skips, never runs
		{Part: 1, Real: true, Want: 0},  // skips, day 99 has no input
	})
	want := "p1:ab p1:cde p2:x"
	if got := strings.Join(ran, " "); got != want {
		t.Errorf("parts ran = %q, want %q", got, want)
	}
}

func TestRunWithNoCases(t *testing.T) {
	Run(t, 99, neverCalled, func(string) int { panic("no") }, nil)
}
