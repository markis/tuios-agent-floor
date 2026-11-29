package text

import (
	"testing"

	"tuios-agent-floor/internal/scene/layout"
)

// open is an office no chrome covers: its text runs on past every side.
var open = layout.Bounds{W: 65535, H: 65535}

// A run's box set before its area moves in whole, one running past the area's far
// edge is cut there, and one wholly past it shows nothing.
func TestAKeptBoxMovesInAtTheNearEdgeAndIsCutAtTheFar(t *testing.T) {
	for _, tc := range []struct {
		name       string
		start, n   int
		area, want layout.Span
	}{
		{"moved in, whole", 2, 4, layout.Span{Start: 5, End: 20}, layout.Span{Start: 5, End: 9}},
		{"cut at the far edge", 17, 6, layout.Span{Start: 5, End: 20}, layout.Span{Start: 17, End: 20}},
		{"wholly past", 25, 3, layout.Span{Start: 5, End: 20}, layout.Span{Start: 25, End: 25}},
	} {
		if got := kept(tc.start, tc.n, tc.area); got != tc.want {
			t.Errorf("%s: kept(%d, %d, %v) = %v, want %v", tc.name, tc.start, tc.n, tc.area, got, tc.want)
		}
	}
}

// On the half-block a point's cell is its own column and the cell row its pixel
// row is in. The reference's other grids are the cutaway's.
func TestAClassicCellLandsUnderItsCentre(t *testing.T) {
	for y := range 60 {
		for x := range 60 {
			if cell := cellOf(layout.Point{X: x, Y: y}); cell != (layout.Point{X: x, Y: y / 2}) {
				t.Fatalf("(%d, %d) in cell %v, want (%d, %d)", x, y, cell, x, y/2)
			}
		}
	}
}

// The cells inside an area start at the first cell past its near edge and stop
// before the cell its far edge cuts.
func TestTheCellsInsideAnAreaRoundInAtBothEnds(t *testing.T) {
	got := cellsInside(layout.Bounds{X: 0, Y: 7, W: 5, H: 160})
	if want := [2]layout.Span{{Start: 0, End: 5}, {Start: 4, End: 83}}; got != want {
		t.Fatalf("cells inside = %v, want %v", got, want)
	}
	if rows := cellsInside(layout.Bounds{X: 3, Y: 3, W: 2, H: 2})[1]; !rows.Empty() {
		t.Errorf("an area inside one cell row holds rows %v", rows)
	}
}

// A badge centers on its anchor in the cell row LabelGap rows over it, whichever
// pixel row of a cell its anchor falls on: the half-block part of
// world_text_paints_where_line_at_puts_it.
func TestABadgeLineCentersLabelGapRowsOverItsAnchor(t *testing.T) {
	const w = 1 + 7 // the marker and "cc·repo"
	for _, tc := range []struct{ y, row int }{{9, 3}, {10, 4}} {
		col, row, cells := LineAt(layout.Point{X: 40, Y: tc.y}, Over, w, open)
		if col != 40-w/2 || row != tc.row || cells != w {
			t.Errorf("a badge at y %d: (%d, %d) %d cells, want (%d, %d) %d", tc.y, col, row, cells, 40-w/2, tc.row, w)
		}
	}
}

// Left starts a line at its point, Right ends it there, Center centers it on it by
// cells, all in the row of the point's own cell.
func TestEachAlignPlacesTheLineByItsPoint(t *testing.T) {
	at := layout.Point{X: 28, Y: 9}
	for _, tc := range []struct {
		align Align
		w     int
		col   int
	}{
		{Left, 9, 28}, {Right, 9, 19}, {Center, 8, 24}, {Center, 9, 24}, {Over, 9, 24},
	} {
		col, row, cells := LineAt(at, tc.align, tc.w, open)
		wantRow := 4
		if tc.align == Over {
			wantRow = 3
		}
		if col != tc.col || row != wantRow || cells != tc.w {
			t.Errorf("align %d, %d cells: (%d, %d) %d, want (%d, %d) %d", tc.align, tc.w, col, row, cells, tc.col, wantRow, tc.w)
		}
	}
}

// A line set before its area moves in, at both edges; one running past the area's
// far edge is cut there, by the cells it has; a row past the area shows nothing.
func TestALineKeepsToItsArea(t *testing.T) {
	area := layout.Bounds{X: 4, Y: 6, W: 20, H: 10} // cells 4..24, rows 3..8
	for _, tc := range []struct {
		name            string
		at              layout.Point
		align           Align
		w               int
		col, row, cells int
	}{
		{"moved in on the left", layout.Point{X: 5, Y: 10}, Center, 6, 4, 5, 6},
		{"moved in at the top", layout.Point{X: 10, Y: 0}, Left, 3, 10, 3, 3},
		{"a badge at the top", layout.Point{X: 10, Y: 7}, Over, 3, 9, 3, 3},
		{"cut on the right", layout.Point{X: 20, Y: 10}, Left, 6, 20, 5, 4},
		{"wholly past the right", layout.Point{X: 30, Y: 10}, Left, 6, 30, 5, 0},
		{"below the area", layout.Point{X: 10, Y: 16}, Left, 3, 10, 8, 0},
		{"its last row", layout.Point{X: 10, Y: 15}, Left, 3, 10, 7, 3},
		{"wider than the area", layout.Point{X: 0, Y: 10}, Left, 40, 4, 5, 20},
	} {
		col, row, cells := LineAt(tc.at, tc.align, tc.w, area)
		if col != tc.col || row != tc.row || cells != tc.cells {
			t.Errorf("%s: (%d, %d) %d cells, want (%d, %d) %d", tc.name, col, row, cells, tc.col, tc.row, tc.cells)
		}
	}
}

// A point near the canvas's top-left never puts a line at a negative cell: the
// reference's coordinates saturate at 0.
func TestALineNeverStartsBeforeTheCanvas(t *testing.T) {
	for _, align := range []Align{Over, Left, Right, Center} {
		for _, at := range []layout.Point{{X: 0, Y: 0}, {X: 1, Y: 1}, {X: -3, Y: -5}} {
			if col, row, _ := LineAt(at, align, 10, open); col < 0 || row < 0 {
				t.Errorf("align %d at %v: (%d, %d)", align, at, col, row)
			}
		}
	}
	if col, row, cells := LineAt(layout.Point{X: 3, Y: 1}, Over, 4, open); col != 1 || row != 0 || cells != 4 {
		t.Errorf("a badge over the top row: (%d, %d) %d, want (1, 0) 4", col, row, cells)
	}
}
