package aoc

import "testing"

func TestGrid(t *testing.T) {
	g := ParseGrid("#..\n.S#\n")
	if g.W != 3 || g.H != 2 {
		t.Fatalf("size = %dx%d, want 3x2", g.W, g.H)
	}
	if p, ok := g.Find('S'); !ok || p != (Point{1, 1}) {
		t.Errorf("Find('S') = %v, %v, want {1 1}, true", p, ok)
	}
	if _, ok := g.Find('Z'); ok {
		t.Error("Find('Z') found something")
	}
	if g.At(Point{2, 1}) != '#' {
		t.Errorf("At({2 1}) = %q, want '#'", g.At(Point{2, 1}))
	}
	for _, p := range []Point{{-1, 0}, {3, 0}, {0, 2}, {0, -1}} {
		if g.In(p) {
			t.Errorf("In(%v) = true, want false", p)
		}
	}
}

func TestPoint(t *testing.T) {
	if got := (Point{1, 2}).Add(Point{-3, 4}); got != (Point{-2, 6}) {
		t.Errorf("Add = %v", got)
	}
	seen := map[Point]bool{}
	for _, d := range Dirs8 {
		seen[d] = true
	}
	if len(seen) != 8 || seen[Point{}] {
		t.Errorf("Dirs8 should be 8 distinct non-zero offsets, got %v", Dirs8)
	}
	for _, d := range Dirs4 {
		if abs(d.X)+abs(d.Y) != 1 {
			t.Errorf("Dirs4 has non-orthogonal step %v", d)
		}
	}
	if got := (Point{1, 2}).Mul(3); got != (Point{3, 6}) {
		t.Errorf("Mul = %v", got)
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
