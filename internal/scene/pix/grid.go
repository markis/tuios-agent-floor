package pix

// Grid is a w×h row-major grid of T, origin top-left.
type Grid[T any] struct {
	w, h  int
	cells []T
}

// NewGrid returns a w×h grid with every cell set to fill.
func NewGrid[T any](w, h int, fill T) *Grid[T] {
	w, h = max(w, 0), max(h, 0)
	cells := make([]T, w*h)
	for i := range cells {
		cells[i] = fill
	}
	return &Grid[T]{w: w, h: h, cells: cells}
}

// W is the width in cells.
func (g *Grid[T]) W() int { return g.w }

// H is the height in cells.
func (g *Grid[T]) H() int { return g.h }

// Cells is the flat row-major cell data, w*h long.
func (g *Grid[T]) Cells() []T { return g.cells }

func (g *Grid[T]) index(x, y int) (int, bool) {
	if x < 0 || y < 0 || x >= g.w || y >= g.h {
		return 0, false
	}
	return y*g.w + x, true
}

// Get returns the cell at (x, y), or false out of bounds.
func (g *Grid[T]) Get(x, y int) (T, bool) {
	i, ok := g.index(x, y)
	if !ok {
		var zero T
		return zero, false
	}
	return g.cells[i], true
}

// Set stores v at (x, y); out of bounds it is a no-op, because callers stamp
// padded rects that may extend past the edge.
func (g *Grid[T]) Set(x, y int, v T) {
	if i, ok := g.index(x, y); ok {
		g.cells[i] = v
	}
}
