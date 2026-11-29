package blueprint

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// floorDifference names the first field in which floor b is not floor a, as
// Build reads them, with the two values; "" where they are the same. It looks
// at the pack, the viewport, the desks, the pieces, the regions, the walls, the
// finishes, the blocked floor, the lane and the cap, in that order, a list's
// length before its items. Build ignores the row of a piece on the wall or the
// band, so that row is no difference; and it reads blocked boxes only for the
// cells they cover together, so two lists that cover the same cells are the
// same, however they cut them into boxes.
func floorDifference(a, b *layout.Floor) string {
	switch {
	case a == nil && b == nil:
		return ""
	case a == nil || b == nil:
		return fmt.Sprintf("Floor: %v against %v", a, b)
	case a.Pack != b.Pack:
		return "Pack: the entries of one pack against those of another"
	case a.Viewport != b.Viewport:
		return fmt.Sprintf("Viewport: %+v against %+v", a.Viewport, b.Viewport)
	}
	for _, d := range []string{
		listDifference("Desks", "desk", a.Desks, b.Desks, whole[layout.HomeDesk]),
		listDifference("Pieces", "piece", a.Pieces, b.Pieces, pieceDifference),
		listDifference("Regions", "region", a.Regions, b.Regions, whole[layout.Region]),
		listDifference("Walls", "wall", a.Walls, b.Walls, wallDifference),
		listDifference("Finishes", "finish", a.Finishes, b.Finishes, whole[layout.Finish]),
	} {
		if d != "" {
			return d
		}
	}
	switch {
	case !sameCells(a.Blocked, b.Blocked):
		return fmt.Sprintf("Blocked: the cells of %v against those of %v", a.Blocked, b.Blocked)
	case a.Lane != b.Lane:
		return fmt.Sprintf("Lane: %q against %q", a.Lane, b.Lane)
	case (a.MaxDesks == nil) != (b.MaxDesks == nil) || (a.MaxDesks != nil && *a.MaxDesks != *b.MaxDesks):
		return fmt.Sprintf("MaxDesks: %s against %s", capText(a.MaxDesks), capText(b.MaxDesks))
	}
	return ""
}

// listDifference is the first difference between lists a and b: their lengths,
// named plural, or else the first item that differs, named one and its index,
// as item tells it.
func listDifference[T any](plural, one string, a, b []T, item func(x, y T) string) string {
	if len(a) != len(b) {
		return fmt.Sprintf("%s: %d against %d", plural, len(a), len(b))
	}
	for i := range a {
		if d := item(a[i], b[i]); d != "" {
			return fmt.Sprintf("%s %d%s", one, i, d)
		}
	}
	return ""
}

// whole is how x and y differ as a whole: not at all, or as their values.
func whole[T comparable](x, y T) string {
	if x == y {
		return ""
	}
	return fmt.Sprintf(": %+v against %+v", x, y)
}

// pieceDifference names the first field of piece y that is not x's, its row
// left out where x hangs on the wall or the band.
func pieceDifference(x, y layout.Placed) string {
	hung := x.OnWall || x.OnBand
	switch {
	case x.Piece != y.Piece:
		return fmt.Sprintf(" Piece: %s against %s", entryText(x.Piece), entryText(y.Piece))
	case x.At.X != y.At.X || (!hung && x.At.Y != y.At.Y):
		return fmt.Sprintf(" At: %v against %v", x.At, y.At)
	case x.Facing != y.Facing:
		return fmt.Sprintf(" Facing: %d against %d", x.Facing, y.Facing)
	case x.Optional != y.Optional:
		return fmt.Sprintf(" Optional: %d against %d", x.Optional, y.Optional)
	case x.OnWall != y.OnWall:
		return fmt.Sprintf(" OnWall: %t against %t", x.OnWall, y.OnWall)
	case x.OnBand != y.OnBand:
		return fmt.Sprintf(" OnBand: %t against %t", x.OnBand, y.OnBand)
	case x.SortSouth != y.SortSouth:
		return fmt.Sprintf(" SortSouth: %t against %t", x.SortSouth, y.SortSouth)
	}
	return ""
}

// wallDifference is how wall y is not wall x: its region, side or doors.
func wallDifference(x, y layout.WallEdge) string {
	if x.Region == y.Region && x.Side == y.Side && slices.Equal(x.Doors, y.Doors) {
		return ""
	}
	return fmt.Sprintf(": %+v against %+v", x, y)
}

// entryText is e's name, or "no entry".
func entryText(e *art.Furniture) string {
	if e == nil {
		return "no entry"
	}
	return e.Name
}

// capText is a cap's value, or "none".
func capText(n *int) string {
	if n == nil {
		return "none"
	}
	return strconv.Itoa(*n)
}

// sameCells reports whether boxes a and b, together, cover the same cells. It
// cuts the rows at every box's top and bottom edge, and compares, band by
// band, the columns each list covers there.
func sameCells(a, b []layout.Bounds) bool {
	var edges []int
	for _, box := range slices.Concat(a, b) {
		if box.W > 0 && box.H > 0 {
			edges = append(edges, box.Y, box.Bottom())
		}
	}
	slices.Sort(edges)
	edges = slices.Compact(edges)
	for i := 1; i < len(edges); i++ {
		if !slices.Equal(columnsCovered(a, edges[i-1], edges[i]), columnsCovered(b, edges[i-1], edges[i])) {
			return false
		}
	}
	return true
}

// columnsCovered is the columns boxes cover across the rows y0 to y1-1, which
// no box's edge cuts, as runs west to east, each a start and an end past it.
func columnsCovered(boxes []layout.Bounds, y0, y1 int) [][2]int {
	var runs [][2]int
	for _, box := range boxes {
		if box.W > 0 && box.H > 0 && box.Y <= y0 && box.Bottom() >= y1 {
			runs = append(runs, [2]int{box.X, box.Right()})
		}
	}
	slices.SortFunc(runs, func(p, q [2]int) int { return cmp.Compare(p[0], q[0]) })
	var merged [][2]int
	for _, r := range runs {
		if n := len(merged); n > 0 && r[0] <= merged[n-1][1] {
			merged[n-1][1] = max(merged[n-1][1], r[1])
			continue
		}
		merged = append(merged, r)
	}
	return merged
}
