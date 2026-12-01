package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestNewDay(t *testing.T) {
	root := t.TempDir()
	if err := newDay(root, 7, false); err != nil {
		t.Fatal(err)
	}

	src, err := os.ReadFile(filepath.Join(root, "days", "day07", "day07.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"package day07", "adventofcode.com/2026/day/7", "func Part1(input string) int", "func Part2(input string) int"} {
		if !strings.Contains(string(src), want) {
			t.Errorf("day07.go missing %q", want)
		}
	}

	test, err := os.ReadFile(filepath.Join(root, "days", "day07", "day07_test.go"))
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"package day07", "const day = 7", "aoc.Run(t, day, Part1, Part2, cases)", "func BenchmarkPart1"} {
		if !strings.Contains(string(test), want) {
			t.Errorf("day07_test.go missing %q", want)
		}
	}
}

func TestNewDayRefusesOverwrite(t *testing.T) {
	root := t.TempDir()
	if err := newDay(root, 1, false); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(root, "days", "day01", "day01.go")
	if err := os.WriteFile(path, []byte("my solution"), 0o600); err != nil {
		t.Fatal(err)
	}

	if err := newDay(root, 1, false); err == nil || !strings.Contains(err.Error(), "just new 1 force") {
		t.Errorf("second newDay without force: err = %v, want hint 'just new 1 force'", err)
	}
	if b, _ := os.ReadFile(path); string(b) != "my solution" {
		t.Error("newDay without force overwrote an existing solution")
	}

	if err := newDay(root, 1, true); err != nil {
		t.Errorf("newDay with force: %v", err)
	}
}

func TestNewDayRejectsBadDay(t *testing.T) {
	for _, d := range []int{0, 13, -1} {
		if err := newDay(t.TempDir(), d, false); err == nil {
			t.Errorf("newDay(%d) returned no error", d)
		}
	}
}
