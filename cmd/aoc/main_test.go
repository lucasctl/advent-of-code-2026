package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestCLIUsage(t *testing.T) {
	for _, args := range [][]string{{}, {"bogus"}, {"run"}, {"run", "x"}, {"run", "1", "3"}, {"fetch", "99"}, {"new"}} {
		var stderr bytes.Buffer
		if code := cli(args, &bytes.Buffer{}, &stderr); code != 2 {
			t.Errorf("cli(%q) = %d, want 2", args, code)
		}
		if !strings.Contains(stderr.String(), "usage") && !strings.Contains(stderr.String(), "day") {
			t.Errorf("cli(%q) stderr = %q, want a usage hint", args, stderr.String())
		}
	}
}

func TestCLIRunMissingInputExitsOne(t *testing.T) {
	inTempRepo(t)
	var stderr bytes.Buffer
	if code := cli([]string{"run", "1"}, &bytes.Buffer{}, &stderr); code != 1 {
		t.Errorf("exit = %d, want 1", code)
	}
	if !strings.Contains(stderr.String(), "just fetch 1") {
		t.Errorf("stderr = %q", stderr.String())
	}
}
