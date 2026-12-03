package aoc

// Point is a position on a grid. X grows to the right, Y grows downwards,
// matching how grid inputs read on screen.
type Point struct{ X, Y int }

// Add returns p moved by q.
func (p Point) Add(q Point) Point { return Point{p.X + q.X, p.Y + q.Y} }

// Multiply a point by a scalar.
func (p Point) Mul(s int) Point { return Point{p.X * s, p.Y * s} }

var (
	// Up, Right, Down and Left are unit steps.
	Up        = Point{0, -1}
	Right     = Point{1, 0}
	Down      = Point{0, 1}
	Left      = Point{-1, 0}
	UpLeft    = Point{-1, -1}
	UpRight   = Point{1, -1}
	DownRight = Point{1, 1}
	DownLeft  = Point{-1, 1}

	// Dirs4 lists the orthogonal neighbours in clockwise order from Up.
	Dirs4 = [4]Point{Up, Right, Down, Left}
	// Dirs8 adds the diagonals, still clockwise from Up.
	Dirs8 = [8]Point{Up, UpRight, Right, DownRight, Down, DownLeft, Left, UpLeft}
)

// Grid is a rectangular block of characters, indexed as Cells[y][x].
type Grid struct {
	Cells [][]byte
	W, H  int
}

// ParseGrid turns a block of lines into a Grid. Rows are copied, so changing
// a cell never touches the original string.
func ParseGrid(s string) Grid {
	lines := Lines(s)
	g := Grid{Cells: make([][]byte, len(lines)), H: len(lines)}
	for y, l := range lines {
		g.Cells[y] = []byte(l)
	}
	if g.H > 0 {
		g.W = len(g.Cells[0])
	}
	return g
}

// In reports whether p is inside the grid.
func (g Grid) In(p Point) bool { return p.X >= 0 && p.Y >= 0 && p.X < g.W && p.Y < g.H }

// At returns the cell at p. It panics if p is outside; check with In first.
func (g Grid) At(p Point) byte { return g.Cells[p.Y][p.X] }

// Find returns the first cell equal to b, scanning row by row.
func (g Grid) Find(b byte) (Point, bool) {
	for y, row := range g.Cells {
		for x, c := range row {
			if c == b {
				return Point{x, y}, true
			}
		}
	}
	return Point{}, false
}
