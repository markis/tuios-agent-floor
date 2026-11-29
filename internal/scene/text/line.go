package text

import "tuios-agent-floor/internal/scene/layout"

// LabelGap is the pixel rows between a badge's point and the line it sits on.
const LabelGap = 2

// LineAt is where a line width cells wide lands on the half-block's cells, placed
// by at as align says and kept to the cells wholly inside within: its first
// column, its row, and the cells of it that show. Over centers it on at, LabelGap
// rows above; Left starts it at at, Right ends it there, Center centers it on at.
// A line that would start before within's first cell moves in, one running past
// its last is cut there, and one whose row is past within's last shows no cell.
//
//nolint:gocritic // the results are col, row and cells; nonamedreturns bars naming them
func LineAt(at layout.Point, align Align, width int, within layout.Bounds) (int, int, int) {
	anchor := at
	if align == Over {
		anchor.Y -= LabelGap
	}
	cell := cellOf(anchor)
	x := cell.X
	switch align {
	case Left:
	case Right:
		x -= width
	case Over, Center:
		x -= width / 2
	}
	inside := cellsInside(within)
	xs, ys := kept(x, width, inside[0]), kept(cell.Y, 1, inside[1])
	if ys.Empty() {
		return xs.Start, ys.Start, 0
	}
	return xs.Start, ys.Start, xs.Len()
}

// cellOf is the half-block cell over pixel p, its column and row: p's column, and
// the cell row p's row is in. The reference's coordinates are unsigned, so a point
// before the canvas is at its edge.
func cellOf(p layout.Point) layout.Point {
	return layout.Point{X: max(p.X, 0), Y: max(p.Y, 0) / layout.CellRows}
}

// cellsInside is the columns and the rows of the half-block cells wholly inside b.
func cellsInside(b layout.Bounds) [2]layout.Span {
	top := max(b.Y, 0)
	return [2]layout.Span{
		{Start: max(b.X, 0), End: b.Right()},
		{Start: (top + layout.CellRows - 1) / layout.CellRows, End: b.Bottom() / layout.CellRows},
	}
}

// kept is what shows of a box n long on one axis, set to start at start and kept
// to area: moved off the area's near edge and cut at its far one, so it starts
// where it is set and may end short, or be empty.
func kept(start, n int, area layout.Span) layout.Span {
	start = max(start, area.Start)
	return layout.Span{Start: start, End: max(min(start+n, area.End), start)}
}
