package aoc

import (
	"fmt"
	"testing"
)

// fakeTB records what Check does without stopping the real test.
type fakeTB struct {
	testing.TB
	skipped bool
	errors  []string
}

func (f *fakeTB) Helper()                   {}
func (f *fakeTB) Skip(args ...any)          { f.skipped = true }
func (f *fakeTB) Errorf(s string, a ...any) { f.errors = append(f.errors, fmt.Sprintf(s, a...)) }

func TestCheck(t *testing.T) {
	double := func(s string) int { return 2 * len(s) }
	called := false
	spy := func(string) int { called = true; return 0 }

	t.Run("passes", func(t *testing.T) {
		f := &fakeTB{}
		Check(f, double, "abc", 6)
		if f.skipped || len(f.errors) > 0 {
			t.Errorf("skipped=%v errors=%v, want neither", f.skipped, f.errors)
		}
	})
	t.Run("reports wrong answer", func(t *testing.T) {
		f := &fakeTB{}
		Check(f, double, "abc", 7)
		if len(f.errors) != 1 {
			t.Errorf("errors = %v, want one", f.errors)
		}
	})
	t.Run("skips zero want without running the part", func(t *testing.T) {
		f := &fakeTB{}
		Check(f, spy, "abc", 0)
		if !f.skipped || called {
			t.Errorf("skipped=%v called=%v, want skipped and not called", f.skipped, called)
		}
	})
	t.Run("skips empty input", func(t *testing.T) {
		f := &fakeTB{}
		Check(f, spy, "", 5)
		if !f.skipped || called {
			t.Errorf("skipped=%v called=%v, want skipped and not called", f.skipped, called)
		}
	})
	t.Run("works with string answers", func(t *testing.T) {
		f := &fakeTB{}
		Check(f, func(s string) string { return s + "!" }, "hi", "hi!")
		if f.skipped || len(f.errors) > 0 {
			t.Errorf("skipped=%v errors=%v", f.skipped, f.errors)
		}
	})
}
