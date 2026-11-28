// Package layout is the office's geometry: rectangles and viewports, the
// furniture table, the walkable mask with its coarse routing grid, the north
// wall's windows, and Compute, which lays a whole office out from a viewport and
// a floor's seed. It ports pixtuoid's scene layout; the compass is screen-space,
// so east is +x, south is +y and north is the top.
//
// Pixel and layout coordinates are int. The reference keeps them in u16, where
// a subtraction that would go below 0 saturates (clamped at 0 here) or panics
// (an underflow its callers rule out, noted where it matters), and where a sum
// past 65535 saturates or panics: ints do not reach it, and no layout is that
// large, so sums are not clamped above.
package layout

import "tuios-office/internal/scene/art"

// maxCoord is the largest u16 coordinate, the cap the reference puts on a
// union's size.
const maxCoord = 65535

// Bounds is a rectangle in buffer pixels, half-open: it holds columns X to
// X+W-1 and rows Y to Y+H-1.
type Bounds struct {
	X, Y, W, H int
}

// Right is the column past its east edge.
func (b Bounds) Right() int { return b.X + b.W }

// Bottom is the row past its south edge.
func (b Bounds) Bottom() int { return b.Y + b.H }

// Union is the least box holding both, its size capped at 65535 as the u16
// the reference holds it in (two boxes on one buffer never need more).
func (b Bounds) Union(o Bounds) Bounds {
	x, y := min(b.X, o.X), min(b.Y, o.Y)
	span := func(from, to int) int { return min(to-from, maxCoord) }
	return Bounds{
		X: x,
		Y: y,
		W: span(x, max(b.Right(), o.Right())),
		H: span(y, max(b.Bottom(), o.Bottom())),
	}
}

// Contains reports whether the half-open box holds pixel p.
func (b Bounds) Contains(p Point) bool {
	return b.Overlaps(Bounds{p.X, p.Y, 1, 1})
}

// Overlaps reports whether the two half-open boxes share a pixel. A
// zero-sized box shares none.
func (b Bounds) Overlaps(o Bounds) bool {
	return b.W > 0 && b.H > 0 && o.W > 0 && o.H > 0 &&
		b.X < o.Right() && o.X < b.Right() &&
		b.Y < o.Bottom() && o.Y < b.Bottom()
}

// SharesColumns reports whether the two half-open boxes share a column,
// whatever their rows.
func (b Bounds) SharesColumns(o Bounds) bool {
	b.Y, b.H = 0, 1
	o.Y, o.H = 0, 1
	return b.Overlaps(o)
}

// Widened is the box grown dx columns on each side, its west edge clamped at
// column 0 and its east edge kept.
func (b Bounds) Widened(dx int) Bounds {
	x := max(b.X-dx, 0)
	b.W = b.X + b.W + dx - x
	b.X = x
	return b
}

// Point is a position in buffer pixels.
type Point struct {
	X, Y int
}

// Size is a width and height in pixels.
type Size struct {
	W, H int
}

// Insets is how far a painter's own chrome reaches in from each edge of the
// viewport: under it the office paints only its floor, walls and sky, and
// places nothing that carries information or takes a press.
type Insets struct {
	Top, Right, Bottom, Left int
}

// Viewport is what a painter draws the office on: its whole extent and the
// insets its chrome covers.
type Viewport struct {
	Size   Size
	Insets Insets
}

// Full is a w by h viewport no chrome covers.
func Full(w, h int) Viewport { return Viewport{Size: Size{w, h}} }

// Inner is the area inside the insets; false where they leave none.
func (v Viewport) Inner() (Bounds, bool) {
	in := v.Insets
	w := v.Size.W - in.Left
	if w < 0 {
		return Bounds{}, false
	}
	w -= in.Right
	if w < 0 {
		return Bounds{}, false
	}
	h := v.Size.H - in.Top
	if h < 0 {
		return Bounds{}, false
	}
	h -= in.Bottom
	if h < 0 {
		return Bounds{}, false
	}
	if w == 0 || h == 0 {
		return Bounds{}, false
	}
	return Bounds{in.Left, in.Top, w, h}, true
}

// Span is a half-open run of columns or rows, Start to End-1.
type Span struct {
	Start, End int
}

// Len is its length, 0 for an inverted run.
func (s Span) Len() int { return max(s.End-s.Start, 0) }

// Empty reports whether it holds nothing.
func (s Span) Empty() bool { return s.End <= s.Start }

// Contains reports whether v lies in it.
func (s Span) Contains(v int) bool { return v >= s.Start && v < s.End }

// Pct is the integer percentage of v, floor semantics. The product is held
// wide, as the reference holds it in u32, and the result wraps to 16 bits as
// its `as u16` does.
func Pct(v, n int) int { return (v * n / 100) & maxCoord }

// ObstaclePadPx is the wider mask pad (px), around the solid pieces characters
// route AROUND rather than scrape along.
const ObstaclePadPx = 2

// WallBandToTopMargin is the office room's wall_band_to_top_margin, which
// blueprint's apron rows read until blueprint has a pack to read it from (Task
// 7b removes it). Nothing in layout reads it: layout reads the room's.
const WallBandToTopMargin = 4

// WallBandH is the visible north wall band's height in px for a top margin:
// the margin less room's carpet apron (its wall_band_to_top_margin rows), which
// renders as carpet, not wall, so the mask blocks only down to the band
// bottom. The reference's u16 subtraction panics below the apron; callers keep
// the margin above it.
func WallBandH(room *art.Room, topMargin int) int { return topMargin - room.WallBandToTopMargin }

// Rows of desk art: SURFACE below the desk's y, the front edge and the legs.
const (
	DeskSurfaceRows = 5
	DeskFrontRows   = 1
	DeskLegRows     = 2
)

// DeskH is the desk body height in SLOT units, the N-S pod pitch; the blocked
// ground is only the desk entry's footprint deep, as only the front edge and
// legs touch the floor. Its visual height, DeskH+2, equals
// DeskSurfaceRows+DeskFrontRows+DeskLegRows.
const DeskH = 6

// CellRows is the buffer rows a half-block terminal cell shows.
const CellRows = 2

// ClassicOfficeDesks is the stable "one classic office worth of desks"
// reference, NOT a cap: production layouts fill the buffer's physical space.
const ClassicOfficeDesks = 16

// MinDualMeetingH is the least height a dual-meeting floor takes.
const MinDualMeetingH = 80

// PodSide is the number of desks per side in a pod.
const PodSide = 2

// The pod grid's gaps. IntraPodGapX separates two desks of one pod;
// IntraPodGapY the two stacked in one pod, a step (DeskH + gap) that must stay
// even or the pod's rows land on different half-block parities.
// InterPodAisleX and InterPodAisleY separate adjacent pod columns and rows;
// the N-S one is deliberately the smaller, as screens are landscape.
const (
	IntraPodGapX   = 12
	IntraPodGapY   = 6
	InterPodAisleX = 20
	InterPodAisleY = 18
)

// FloorIndicatorRows is the rows over a door whose top row is doorY that the
// terminal's floor indicator writes its text across: the room's
// floor_indicator_rows, from the top of the whole cells above the door's that
// hold them, on the cells counted from innerTop, the north edge inside the
// insets. The reference's u16 doorY-innerTop panics below 0; callers keep the
// door under the inset.
func FloorIndicatorRows(room *art.Room, doorY, innerTop int) Span {
	cells := (room.FloorIndicatorRows + CellRows - 1) / CellRows
	top := max((doorY-innerTop)/CellRows-cells, 0)*CellRows + innerTop
	return Span{top, top + room.FloorIndicatorRows}
}

// ExitSignPos is where the exit sign hangs over a door at door: centered above
// its floor indicator; false where that would climb above the room's window
// top under innerTop.
func ExitSignPos(pack *art.Pack, door Point, innerTop int) (Point, bool) {
	room := pack.Room()
	sign := Def(pack, ExitSign).Visual
	y := FloorIndicatorRows(room, door.Y, innerTop).Start - sign.H
	if y < 0 || y < innerTop+room.WindowTop {
		return Point{}, false
	}
	return Point{door.X + (room.ElevatorW-sign.W)/2, y}, true
}
