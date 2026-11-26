package layout

// Pivot is how a box is positioned relative to its pos, shared by the walkable
// mask (ground footprint rect) and the renderer (sprite blit origin and y-sort
// row), so the three representations of the same fact cannot drift. It is a
// property of the placement ROLE, not the furniture: a whiteboard is Center as
// pod-aisle decor but TopLeft as a wall-hung board.
type Pivot int

const (
	// PivotCenter has pos at the box CENTER. Top-left is pos minus size/2; the
	// y-sort row is the box's south (front) edge. Most furniture.
	PivotCenter Pivot = iota
	// PivotTopLeft has pos at the box's NW corner. Wall-hung decor and the home
	// desk.
	PivotTopLeft
)

// Rect is a box given by its top-left and size.
type Rect struct {
	TL   Point
	Size Size
}

// AnchoredTopLeft is the top-left corner of a w by h box anchored at pos, for
// BOTH the mask footprint rect and the sprite blit origin, so blocked ground
// and painted sprite can't diverge. A centered box's corner clamps at 0, as the
// reference's saturating_sub does.
func AnchoredTopLeft(pivot Pivot, pos Point, w, h int) Point {
	if pivot == PivotCenter {
		return Point{max(pos.X-w/2, 0), max(pos.Y-h/2, 0)}
	}
	return pos
}

// boxed is the size box whose top-left is tl.
func boxed(tl Point, size Size) Bounds {
	return Bounds{tl.X, tl.Y, size.W, size.H}
}

// centered is a center-pinned size box at pos.
func centered(pos Point, size Size) Bounds {
	return boxed(AnchoredTopLeft(PivotCenter, pos, size.W, size.H), size)
}

// rectsOverlap is Bounds.Overlaps for two top-left-and-size rects.
func rectsOverlap(a, b Rect) bool {
	return boxed(a.TL, a.Size).Overlaps(boxed(b.TL, b.Size))
}

// OverlapsWithinClearance reports whether probe overlaps obstacle grown by
// clearance px on every side. Callers pass a Center-anchored obstacle top-left
// (via AnchoredTopLeft) so the grown rect matches the sprite. The grown
// corner clamps at 0 while the size still grows by the full clearance, as in
// the reference.
func OverlapsWithinClearance(probe, obstacle Rect, clearance int) bool {
	grownTL := Point{max(obstacle.TL.X-clearance, 0), max(obstacle.TL.Y-clearance, 0)}
	grown := Size{obstacle.Size.W + 2*clearance, obstacle.Size.H + 2*clearance}
	return rectsOverlap(probe, Rect{grownTL, grown})
}

// SortRowAt is the sort row of a sprite of height h placed at pos: its south
// (front) base row, derived from AnchoredTopLeft so it can never drift from
// where the sprite blits (origin.y + h - 1).
func SortRowAt(pivot Pivot, pos Point, h int) int {
	return AnchoredTopLeft(pivot, pos, 0, h).Y + max(h-1, 0)
}

// CentreYStandingOn is the center y a PivotCenter sprite h tall takes to stand
// on row base: SortRowAt's inverse.
func CentreYStandingOn(base, h int) int {
	return max(base+1-(h-h/2), 0)
}
