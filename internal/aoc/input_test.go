package aoc

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInputPathFromSubdir(t *testing.T) {
	// go test runs with the package dir as cwd, two levels below the repo root.
	p, err := InputPath(3)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasSuffix(p, filepath.Join("inputs", "day03.txt")) {
		t.Errorf("InputPath(3) = %q, want suffix inputs/day03.txt", p)
	}
	root := filepath.Dir(filepath.Dir(p))
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err != nil {
		t.Errorf("parent of inputs dir has no go.mod: %v", err)
	}
}

func TestRepoRootOutsideModule(t *testing.T) {
	t.Chdir(t.TempDir())
	if _, err := RepoRoot(); err == nil {
		t.Error("RepoRoot outside a module returned no error")
	}
}

func TestReadInputMissing(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(dir)
	_, err := ReadInput(5)
	if err == nil || !strings.Contains(err.Error(), "just fetch 5") {
		t.Errorf("ReadInput missing file: err = %v, want hint about 'just fetch 5'", err)
	}
}

func TestReadInput(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "inputs"), 0o750); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "inputs", "day12.txt"), []byte("hello\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	t.Chdir(filepath.Join(dir, "inputs"))
	got, err := ReadInput(12)
	if err != nil || got != "hello\n" {
		t.Errorf("ReadInput(12) = %q, %v", got, err)
	}
}
