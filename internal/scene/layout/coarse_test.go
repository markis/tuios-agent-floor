package layout

import (
	"slices"
	"testing"
)

func neighbors(m *Mask, cell Cell) []Cell {
	reached := m.Coarse().Neighbors(cell)
	out := make([]Cell, 0, len(reached))
	for _, n := range reached {
		out = append(out, n.Cell)
	}
	return out
}

func has(cells []Cell, c Cell) bool {
	return slices.Contains(cells, c)
}

func TestADiagonalStepPastABlockedOrthogonalCellIsRefused(t *testing.T) {
	b := newOpen(32, 32)
	// Cell (2, 1) blocked: the step (1, 1) -> (2, 2) would cut its corner.
	b.MarkBlocked(2*CoarseCellSize, CoarseCellSize, CoarseCellSize, CoarseCellSize, 0)
	m := b.Freeze()
	n := neighbors(m, Cell{1, 1})
	if has(n, Cell{2, 2}) || has(n, Cell{2, 0}) {
		t.Errorf("diagonal past a blocked cell: %v", n)
	}
	if !has(n, Cell{0, 2}) || !has(n, Cell{1, 2}) {
		t.Errorf("the open side still steps: %v", n)
	}
	n = neighbors(m, Cell{2, 2})
	if has(n, Cell{1, 1}) || has(n, Cell{3, 1}) {
		t.Errorf("nor past a blocked vertical neighbor: %v", n)
	}
}

func TestHalfOpenCellsMeetingAtAPixelCornerAreNotCrossable(t *testing.T) {
	b := newOpen(32, 32)
	s := CoarseCellSize
	// Cell (1, 1) open only in its north half, cell (2, 1) only in its south
	// half: both walkable, their open halves touching at one pixel corner.
	b.MarkBlocked(s, s+s/2, s, s/2, 0)
	b.MarkBlocked(2*s, s, s, s/2, 0)
	m := b.Freeze()
	if !CellWalkable(m, 1, 1) || !CellWalkable(m, 2, 1) {
		t.Fatal("both cells are walkable")
	}
	if has(neighbors(m, Cell{1, 1}), Cell{2, 1}) || has(neighbors(m, Cell{2, 1}), Cell{1, 1}) {
		t.Error("they must not be crossable")
	}
}

// A wall's corner splits cell (1, 1)'s open pixels into a piece of six and one
// of two touching it only diagonally: enough open pixels, but no piece big
// enough to stand on.
func TestACellCountsOnlyItsLargestWalkPiece(t *testing.T) {
	s := CoarseCellSize
	cornered := func(joined bool) *Mask {
		b := newOpen(32, 32)
		b.MarkBlocked(s, s, s, s, 0)
		b.markWalkable(s+1, s, s-1, s/2)
		b.markWalkable(s, s+s/2, 1, s/2)
		if joined {
			b.markWalkable(s, s+1, 1, 1)
		}
		return b.Freeze()
	}
	m := cornered(false)
	open := 0
	for _, px := range cellPixels(m.Routed(), 1, 1) {
		if m.Walkable(px.p.X, px.p.Y) {
			open++
		}
	}
	if open != coarseCellWalkableMin {
		t.Fatalf("open pixels: %d, want %d", open, coarseCellWalkableMin)
	}
	if CellWalkable(m, 1, 1) {
		t.Error("split into pieces it must not stand")
	}
	if !CellWalkable(cornered(true), 1, 1) {
		t.Error("joined into one piece, it stands")
	}
}

func TestRoutedAreaStartsOnTheTopMarginPitch(t *testing.T) {
	inner := Bounds{9, 3, 100, 80}
	got := RoutedArea(inner, 20)
	// Row 4: the 17 rows from row 3 to the margin are one over whole cells of 4.
	if want := (Bounds{9, 4, 100, 79}); got != want {
		t.Errorf("got %v, want %v", got, want)
	}
	if got := RoutedArea(inner, 3); got != inner {
		t.Errorf("a floor at the inset row keeps the area: %v", got)
	}
}

func TestCellHoldingIsNoneWestOrNorthOfTheOrigin(t *testing.T) {
	origin := Point{8, 4}
	if c, ok := CellHolding(origin, Point{7, 4}); ok {
		t.Errorf("west: %v", c)
	}
	if c, ok := CellHolding(origin, Point{8, 3}); ok {
		t.Errorf("north: %v", c)
	}
	if c, ok := CellHolding(origin, Point{20, 13}); !ok || c != (Cell{3, 2}) {
		t.Errorf("got %v %v", c, ok)
	}
}

func TestSnapCellClampsOntoTheWestAndNorthEdgesAndIndexesPastTheEastOne(t *testing.T) {
	m := NewMaskBuilder(64, 64, Bounds{8, 8, 48, 48}).Freeze()
	if got := SnapCell(m, Point{0, 0}); got != (Cell{0, 0}) {
		t.Errorf("corner: %v", got)
	}
	if got := SnapCell(m, Point{63, 63}); got != (Cell{13, 13}) {
		t.Errorf("past the east edge: %v", got)
	}
}

func TestCellCentreAndAnchor(t *testing.T) {
	m := newOpen(32, 32).Freeze()
	if got := CellCenter(m, 2, 3); got != (Point{10, 14}) {
		t.Errorf("center: %v", got)
	}
	if got := CellAnchor(m, 2, 3); got != (Point{10, 14}) {
		t.Errorf("open cell anchors on its center: %v", got)
	}
	b := newOpen(32, 32)
	// Block the center pixel's half: the anchor moves to the nearest open pixel,
	// the first in row order among equals.
	b.MarkBlocked(8, 12, 4, 2, 0)
	m = b.Freeze()
	if got := CellAnchor(m, 2, 3); got != (Point{10, 14}) {
		t.Errorf("south half open: %v", got)
	}
	b = newOpen(32, 32)
	b.MarkBlocked(8, 14, 4, 2, 0)
	m = b.Freeze()
	if got := CellAnchor(m, 2, 3); got != (Point{10, 13}) {
		t.Errorf("north half open anchors one row up: %v", got)
	}
}

func TestSnapWhereSearchesRingsAndStaysInGrid(t *testing.T) {
	fits := func(want Cell) func(Cell) bool { return func(c Cell) bool { return c == want } }
	if got, ok := SnapWhere(Cell{2, 2}, 8, 8, 3, fits(Cell{2, 2})); !ok || got != (Cell{2, 2}) {
		t.Errorf("on the cell: %v %v", got, ok)
	}
	if got, ok := SnapWhere(Cell{2, 2}, 8, 8, 3, fits(Cell{5, 0})); !ok || got != (Cell{5, 0}) {
		t.Errorf("three rings out: %v %v", got, ok)
	}
	if _, ok := SnapWhere(Cell{2, 2}, 8, 8, 2, fits(Cell{5, 0})); ok {
		t.Error("out of range")
	}
	if _, ok := SnapWhere(Cell{2, 2}, 4, 8, 3, fits(Cell{5, 2})); ok {
		t.Error("a cell off the grid never fits")
	}
	// A start off the grid is never itself returned.
	if got, ok := SnapWhere(Cell{9, 2}, 8, 8, 3, func(Cell) bool { return true }); !ok || got != (Cell{7, 0}) {
		t.Errorf("off-grid start: %v %v", got, ok)
	}
	// Ring order is row-major: the first fitting cell in dy then dx order.
	var order []Cell
	SnapWhere(Cell{3, 3}, 8, 8, 1, func(c Cell) bool { order = append(order, c); return false })
	want := []Cell{{3, 3}, {2, 2}, {3, 2}, {4, 2}, {2, 3}, {4, 3}, {2, 4}, {3, 4}, {4, 4}}
	if len(order) != len(want) {
		t.Fatalf("probed %v", order)
	}
	for i := range want {
		if order[i] != want[i] {
			t.Fatalf("probed %v, want %v", order, want)
		}
	}
}
