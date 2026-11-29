package layout

import (
	"math/bits"

	"tuios-agent-floor/internal/scene/pix"
)

// The shared coarse routing-grid primitives: the ONE definition of the cell
// coarsening the A* router and the reachability BFS both ride, so "reachable
// here" agrees with "routable here".

// CoarseCellSize is the coarse-cell edge in px. Smaller is more accurate paths
// and more work per query.
const CoarseCellSize = 4

// coarseCellWalkableMin is the fewest pixels of a coarse cell's walk piece for
// the cell to count as walkable: low enough that the grid squeezes through the
// corridors the meeting-room interior needs after furniture padding, high
// enough not to graze furniture edges.
const coarseCellWalkableMin = 8

// Cell is a coarse cell, by column and row.
type Cell struct {
	X, Y int
}

// RoutedArea is the area the coarse grid tiles over an office's area inner
// whose floor starts at row topMargin: inner from its first row on
// topMargin's pitch, so the cells stand where the floor does, the apron under
// the wall band still among them. The reference's u16 topMargin-inner.Y
// panics below 0; callers keep the margin under the inset.
func RoutedArea(inner Bounds, topMargin int) Bounds {
	y := inner.Y + (topMargin-inner.Y)%CoarseCellSize
	inner.H = inner.Bottom() - y
	inner.Y = y
	return inner
}

// CellDims is the coarse grid's size in cells: the whole cells across the
// mask's routed area.
func CellDims(m *Mask) Size {
	return Size{m.coarse.cells.W(), m.coarse.cells.H()}
}

// GridOrigin is the pixel the mask's coarse grid tiles from: its routed
// area's north-west corner.
func GridOrigin(m *Mask) Point { return cellCorner(m.routed, 0, 0) }

// CellHolding is the coarse cell holding pixel p on a grid tiled from origin;
// false west or north of it.
func CellHolding(origin, p Point) (Cell, bool) {
	if p.X < origin.X || p.Y < origin.Y {
		return Cell{}, false
	}
	return Cell{(p.X - origin.X) / CoarseCellSize, (p.Y - origin.Y) / CoarseCellSize}, true
}

// SnapCell is the cell of the mask's coarse grid a snap toward pixel p starts
// from: the one CellHolding it, its column or row clamped onto the grid's west
// or north edge, and past its east or south edge an index off the grid, which
// SnapWhere searches back from.
func SnapCell(m *Mask, p Point) Cell {
	origin := GridOrigin(m)
	onto := Point{max(p.X, origin.X), max(p.Y, origin.Y)}
	c, _ := CellHolding(origin, onto) // never west or north of the corner
	return c
}

// cellCorner is the north-west pixel of coarse cell (cx, cy) over routed.
func cellCorner(routed Bounds, cx, cy int) Point {
	return Point{routed.X + cx*CoarseCellSize, routed.Y + cy*CoarseCellSize}
}

// CellCenter is the center pixel of the mask's coarse cell (cx, cy).
func CellCenter(m *Mask, cx, cy int) Point {
	c := cellCorner(m.routed, cx, cy)
	return Point{c.X + CoarseCellSize/2, c.Y + CoarseCellSize/2}
}

// CellAnchor is the pixel a route turns on in coarse cell (cx, cy): its
// center, or the walk-piece pixel nearest it when the center is off it. A cell
// counts as walkable at half open, so the half holding its center can be a
// wall's, and a walker turning on the center would stand in it. Ties on
// distance go to the northernmost, then the westernmost pixel.
func CellAnchor(m *Mask, cx, cy int) Point {
	center := CellCenter(m, cx, cy)
	piece := m.coarse.cell(Cell{cx, cy}).piece
	best, found := Point{}, false
	var bestKey [3]int
	for _, px := range cellPixels(m.routed, cx, cy) {
		if piece&px.bit == 0 {
			continue
		}
		p := px.p
		key := [3]int{abs(p.X-center.X) + abs(p.Y-center.Y), p.Y, p.X}
		if !found || lessKey(key, bestKey) {
			best, bestKey, found = p, key, true
		}
	}
	if !found {
		return center
	}
	return best
}

func lessKey(a, b [3]int) bool {
	for i := range a {
		if a[i] != b[i] {
			return a[i] < b[i]
		}
	}
	return false
}

func abs(v int) int {
	if v < 0 {
		return -v
	}
	return v
}

// cellBits is a coarse cell's pixels, one bit each, row-major.
type cellBits uint16

// Every pixel of a cell needs a bit.
const _ = uint(16 - CoarseCellSize*CoarseCellSize)

type cellPixel struct {
	bit cellBits
	p   Point
}

// cellPixels is each pixel of coarse cell (cx, cy) over routed with its bit,
// row-major.
func cellPixels(routed Bounds, cx, cy int) []cellPixel {
	c := cellCorner(routed, cx, cy)
	out := make([]cellPixel, 0, CoarseCellSize*CoarseCellSize)
	for dy := range CoarseCellSize {
		for dx := range CoarseCellSize {
			out = append(out, cellPixel{1 << (dy*CoarseCellSize + dx), Point{c.X + dx, c.Y + dy}})
		}
	}
	return out
}

// westColumn is the bits of a cell's west column.
const westColumn = cellBits(1<<0 | 1<<4 | 1<<8 | 1<<12)

// eastColumn is the bits of a cell's east column.
const eastColumn = westColumn << (CoarseCellSize - 1)

// walkPiece is where a walker stands in coarse cell (cx, cy): the largest
// 4-connected piece of its walkable pixels, the first in row order among
// equals. A wall's corner can split a cell's open pixels into pieces touching
// only diagonally, and a walker crossing between them cuts that corner.
func walkPiece(open *pix.Grid[bool], routed Bounds, cx, cy int) cellBits {
	var openBits cellBits
	for _, px := range cellPixels(routed, cx, cy) {
		if isOpen(open, px.p.X, px.p.Y) {
			openBits |= px.bit
		}
	}
	unseen := openBits
	var largest cellBits
	for unseen != 0 {
		piece := unseen & -unseen // the lowest set bit
		for {
			grown := (piece |
				((piece << 1) &^ westColumn) |
				((piece >> 1) &^ eastColumn) |
				(piece << CoarseCellSize) |
				(piece >> CoarseCellSize)) & openBits
			if grown == piece {
				break
			}
			piece = grown
		}
		if bits.OnesCount16(uint16(piece)) > bits.OnesCount16(uint16(largest)) {
			largest = piece
		}
		unseen &^= piece
	}
	return largest
}

// CellWalkable reports whether coarse cell (cx, cy) is walkable: at least
// coarseCellWalkableMin pixels of walk piece.
func CellWalkable(m *Mask, cx, cy int) bool {
	return pieceWalkable(m.coarse.cell(Cell{cx, cy}).piece)
}

func pieceWalkable(piece cellBits) bool {
	return bits.OnesCount16(uint16(piece)) >= coarseCellWalkableMin
}

type cellPiece struct {
	cell  Cell
	piece cellBits
}

// crossable reports whether a walker can cross from coarse cell a into the
// orthogonally adjacent b: does some pixel of a's walk piece on their shared
// edge face one of b's? Both cells can be half open with the open halves on
// opposite sides, meeting only at a pixel corner a straight leg between them
// cuts.
func crossable(a, b cellPiece) bool {
	edge := func(from, to int) (int, int) {
		near := from * CoarseCellSize
		if to > from {
			return near + CoarseCellSize - 1, near + CoarseCellSize
		}
		return near, near - 1
	}
	on := func(c cellPiece, x, y int) bool {
		dx, dy := x-c.cell.X*CoarseCellSize, y-c.cell.Y*CoarseCellSize
		return c.piece&(1<<(dy*CoarseCellSize+dx)) != 0
	}
	if a.cell.Y == b.cell.Y {
		xa, xb := edge(a.cell.X, b.cell.X)
		y0 := a.cell.Y * CoarseCellSize
		for d := range CoarseCellSize {
			if on(a, xa, y0+d) && on(b, xb, y0+d) {
				return true
			}
		}
		return false
	}
	ya, yb := edge(a.cell.Y, b.cell.Y)
	x0 := a.cell.X * CoarseCellSize
	for d := range CoarseCellSize {
		if on(a, x0+d, ya) && on(b, x0+d, yb) {
			return true
		}
	}
	return false
}

// steps are the steps out of a coarse cell, the four orthogonal ones first,
// in the order CoarseGraph.Neighbors yields them and A* pushes them: that
// order ties equal-cost cells, so it is part of every route.
var steps = [8]Cell{
	{1, 0},
	{-1, 0},
	{0, 1},
	{0, -1},
	{1, 1},
	{1, -1},
	{-1, 1},
	{-1, -1},
}

// orthogonalSteps is how many of steps are orthogonal.
const orthogonalSteps = 4

// stepSet is a set of steps, bit i for steps[i].
type stepSet uint8

func stepBit(d Cell) stepSet {
	for i, s := range steps {
		if s == d {
			return 1 << i
		}
	}
	return 0
}

func stepsWhere(from []Cell, can func(Cell) bool) stepSet {
	var set stepSet
	for _, d := range from {
		if can(d) {
			set |= stepBit(d)
		}
	}
	return set
}

// offset is cell moved by d; false west or north of the grid.
func offset(cell, d Cell) (Cell, bool) {
	x, y := cell.X+d.X, cell.Y+d.Y
	if x < 0 || y < 0 {
		return Cell{}, false
	}
	return Cell{x, y}, true
}

type coarseCell struct {
	// piece is its walk piece.
	piece cellBits
	steps stepSet
}

// CoarseGraph is the graph over a Mask's coarse grid: each cell's walk piece
// and the steps out of it, worked out once when the mask freezes. The A*
// expansion and the reach BFS both step through Neighbors, so "reachable" and
// "routable" share ONE neighbor rule.
type CoarseGraph struct {
	cells *pix.Grid[coarseCell]
}

// gridFromFn is a w by h grid whose cell (x, y) is f(x, y), computed row by
// row.
func gridFromFn[T any](w, h int, f func(x, y int) T) *pix.Grid[T] {
	var zero T
	g := pix.NewGrid(w, h, zero)
	for y := range g.H() {
		for x := range g.W() {
			g.Set(x, y, f(x, y))
		}
	}
	return g
}

// getOr is the cell at (x, y), or def out of bounds.
func getOr[T any](g *pix.Grid[T], x, y int, def T) T {
	if v, ok := g.Get(x, y); ok {
		return v
	}
	return def
}

// newCoarseGraph is the graph over the open pixels of the coarse grid tiled
// across routed.
func newCoarseGraph(open *pix.Grid[bool], routed Bounds) *CoarseGraph {
	w, h := routed.W/CoarseCellSize, routed.H/CoarseCellSize
	pieces := gridFromFn(w, h, func(cx, cy int) cellBits { return walkPiece(open, routed, cx, cy) })
	piece := func(c Cell) cellBits { return getOr(pieces, c.X, c.Y, 0) }
	orthogonal := func(from, d Cell) bool {
		to, ok := offset(from, d)
		return ok && pieceWalkable(piece(to)) &&
			crossable(cellPiece{from, piece(from)}, cellPiece{to, piece(to)})
	}
	orthogonals := gridFromFn(w, h, func(cx, cy int) stepSet {
		return stepsWhere(steps[:orthogonalSteps], func(d Cell) bool { return orthogonal(Cell{cx, cy}, d) })
	})
	// A diagonal step needs BOTH orthogonal cells it squeezes between
	// steppable on the way: a walker's straight leg between two diagonal cells
	// crosses their shared corner, so a blocked orthogonal cell puts that
	// corner inside a wall.
	stepped := func(from, d Cell) (Cell, bool) {
		if getOr(orthogonals, from.X, from.Y, 0)&stepBit(d) == 0 {
			return Cell{}, false
		}
		return offset(from, d)
	}
	diagonal := func(c, d Cell) bool {
		via := func(first, then Cell) bool {
			on, ok := stepped(c, first)
			if !ok {
				return false
			}
			_, ok = stepped(on, then)
			return ok
		}
		return via(Cell{d.X, 0}, Cell{0, d.Y}) && via(Cell{0, d.Y}, Cell{d.X, 0})
	}
	return &CoarseGraph{cells: gridFromFn(w, h, func(cx, cy int) coarseCell {
		return coarseCell{
			piece: piece(Cell{cx, cy}),
			steps: getOr(orthogonals, cx, cy, 0) |
				stepsWhere(steps[orthogonalSteps:], func(d Cell) bool { return diagonal(Cell{cx, cy}, d) }),
		}
	})}
}

// cell is coarse cell c, or one with no piece and no steps off the grid.
func (g *CoarseGraph) cell(c Cell) coarseCell {
	return getOr(g.cells, c.X, c.Y, coarseCell{})
}

// Step is a neighboring cell a walker can step to.
type Step struct {
	Cell     Cell
	Diagonal bool
}

// Neighbors are the 8-neighbors of cell a walker can step to, in step order.
func (g *CoarseGraph) Neighbors(cell Cell) []Step {
	set := g.cell(cell).steps
	var out []Step
	for i, d := range steps {
		if set&(1<<i) == 0 {
			continue
		}
		if to, ok := offset(cell, d); ok {
			out = append(out, Step{to, i >= orthogonalSteps})
		}
	}
	return out
}

// Snap is the nearest walkable coarse cell to cell on the w by h grid within
// maxRadius rings (Chebyshev); false when none is in range.
func Snap(m *Mask, cell Cell, w, h, maxRadius int) (Cell, bool) {
	return SnapWhere(cell, w, h, maxRadius, func(c Cell) bool { return CellWalkable(m, c.X, c.Y) })
}

// SnapWhere is Snap to the nearest in-grid cell that fits. Within a ring the
// cells are probed north to south, west to east.
func SnapWhere(cell Cell, w, h, maxRadius int, fits func(Cell) bool) (Cell, bool) {
	if cell.X < w && cell.Y < h && fits(cell) {
		return cell, true
	}
	for r := 1; r <= maxRadius; r++ {
		for dy := -r; dy <= r; dy++ {
			for dx := -r; dx <= r; dx++ {
				if abs(dx) != r && abs(dy) != r {
					continue // ring only
				}
				nx, ny := cell.X+dx, cell.Y+dy
				if nx < 0 || ny < 0 || nx >= w || ny >= h {
					continue
				}
				if fits(Cell{nx, ny}) {
					return Cell{nx, ny}, true
				}
			}
		}
	}
	return Cell{}, false
}
