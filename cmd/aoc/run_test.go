package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/lucasctl/advent-of-code-2026/days"
)

// inTempRepo makes a throwaway repo root (go.mod plus inputs/) and cds into it.
func inTempRepo(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "inputs"), 0o750); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	return dir
}

func TestRunMissingInput(t *testing.T) {
	inTempRepo(t)
	err := runDay(&bytes.Buffer{}, days.All, 4, 0)
	if err == nil || !strings.Contains(err.Error(), "just fetch 4") {
		t.Errorf("err = %v, want hint about 'just fetch 4'", err)
	}
}

func TestRunPrintsAnswers(t *testing.T) {
	dir := inTempRepo(t)
	if err := os.WriteFile(filepath.Join(dir, "inputs", "day02.txt"), []byte("abcd\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	table := map[int]days.Solution{
		2: days.Wrap(func(s string) int { return len(s) }, func(string) string { return "XYZ" }),
	}

	var out bytes.Buffer
	if err := runDay(&out, table, 2, 0); err != nil {
		t.Fatal(err)
	}
	got := out.String()
	for _, want := range []string{"Day 02", "Part 1: 5", "Part 2: XYZ"} {
		if !strings.Contains(got, want) {
			t.Errorf("output %q missing %q", got, want)
		}
	}

	out.Reset()
	if err := runDay(&out, table, 2, 2); err != nil {
		t.Fatal(err)
	}
	if strings.Contains(out.String(), "Part 1") {
		t.Errorf("part=2 still ran part 1: %q", out.String())
	}
}

func TestRunUnknownDay(t *testing.T) {
	inTempRepo(t)
	if err := runDay(&bytes.Buffer{}, map[int]days.Solution{}, 9, 0); err == nil {
		t.Error("runDay on unregistered day returned no error")
	}
}
