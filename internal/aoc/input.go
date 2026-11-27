// Package aoc holds the helpers shared by every day: finding and reading
// puzzle inputs, plus small parsers for the shapes AoC inputs usually take.
package aoc

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"testing"
)

const (
	// Year is the Advent of Code event this repo solves.
	Year = 2026
	// Days is how many puzzles the event has. Since 2025 it runs 12 days.
	Days = 12
)

// RepoRoot walks up from the working directory until it finds go.mod.
// Tests run inside their package directory, so a plain relative path to
// inputs/ would break; this works from anywhere in the repo.
func RepoRoot() (string, error) {
	dir, err := os.Getwd()
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", errors.New("go.mod not found: run from inside the repo")
		}
		dir = parent
	}
}

// InputPath returns where the input for a day lives: inputs/dayNN.txt.
func InputPath(day int) (string, error) {
	root, err := RepoRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, "inputs", fmt.Sprintf("day%02d.txt", day)), nil
}

// ErrNoInput is returned (wrapped) when a day's input file has not been fetched.
var ErrNoInput = errors.New("input not found")

// ReadInput returns the raw contents of a day's input file.
func ReadInput(day int) (string, error) {
	p, err := InputPath(day)
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(p)
	if errors.Is(err, fs.ErrNotExist) {
		return "", fmt.Errorf("%w for day %d, run: just fetch %d", ErrNoInput, day, day)
	}
	if err != nil {
		return "", err
	}
	return string(b), nil
}

// TestInput reads a day's input for a test or benchmark. When the file is
// missing (always the case in CI) it skips instead of failing.
func TestInput(tb testing.TB, day int) string {
	tb.Helper()
	s, err := ReadInput(day)
	if errors.Is(err, ErrNoInput) {
		tb.Skip(err.Error())
	}
	if err != nil {
		tb.Fatal(err)
	}
	return s
}
