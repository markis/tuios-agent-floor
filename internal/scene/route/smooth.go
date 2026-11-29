package route

import (
	"slices"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
)

// detourMargin is how far past the box a segment spans pixelDetour searches: the
// gap joining two half-open routing cells can lie beside either
// (pathfind/mod.rs:332 DETOUR_MARGIN = CELL_SIZE).
const detourMargin = layout.CoarseCellSize

// reconstruct turns A*'s came-from chain into the route's polyline
// (pathfind/mod.rs:268-315). width is the grid's width in cells.
func reconstruct(m *layout.Mask, cameFrom []int, width int, end layout.Cell, from, to layout.Point) []layout.Point {
	cells := []layout.Cell{end}
	for i := end.Y*width + end.X; cameFrom[i] >= 0; {
		i = cameFrom[i]
		cells = append(cells, layout.Cell{X: i % width, Y: i / width})
	}
	anchors := make([]layout.Point, len(cells))
	for i, c := range cells {
		anchors[len(cells)-1-i] = layout.CellAnchor(m, c.X, c.Y)
	}
	pts := keptAnchors(m, anchors, from, to)
	pts = append(pts, to)
	turned := make([]layout.Point, 0, len(pts)*2)
	for i := 0; i+1 < len(pts); i++ {
		turned = append(turned, pts[i])
		turned = append(turned, segmentCorners(m, pts[i], pts[i+1])...)
	}
	turned = append(turned, to)
	return simplifyPolyline(m, turned)
}

// keptAnchors is from followed by the cell anchors the route keeps. A raw
// endpoint replaces the anchor beside it only where the segment it shortens
// stays on open floor: that anchor's cell can be up to half wall.
func keptAnchors(m *layout.Mask, anchors []layout.Point, from, to layout.Point) []layout.Point {
	pts := []layout.Point{from}
	if len(anchors) == 1 {
		if !segmentClear(m, from, to) {
			pts = append(pts, anchors[0])
		}
		return pts
	}
	first, last, inner := anchors[0], anchors[len(anchors)-1], anchors[1:len(anchors)-1]
	next := last
	if len(inner) > 0 {
		next = inner[0]
	}
	if !segmentClear(m, from, next) {
		pts = append(pts, first)
	}
	pts = append(pts, inner...)
	if !segmentClear(m, pts[len(pts)-1], to) {
		pts = append(pts, last)
	}
	return pts
}

// segmentCorners are the corners a segment turns on to stay on open floor: none
// when the straight segment does, an elbow when an L does, else a pixel detour;
// a segment neither clears stays straight (pathfind/mod.rs:320-328).
func segmentCorners(m *layout.Mask, a, b layout.Point) []layout.Point {
	if segmentClear(m, a, b) {
		return nil
	}
	if c, ok := elbow(m, a, b); ok {
		return []layout.Point{c}
	}
	corners, _ := pixelDetour(m, a, b)
	return corners
}

// pixelDetour is the corners of a shortest walk from a to b over open pixels,
// stepping orthogonally inside the box the two span grown by detourMargin,
// pulled straight wherever a segment stays on open floor; false when the box
// holds no such walk (pathfind/mod.rs:339-390).
func pixelDetour(m *layout.Mask, a, b layout.Point) ([]layout.Point, bool) {
	if m.Width() == 0 || m.Height() == 0 {
		return nil, false
	}
	x0, y0 := max(min(a.X, b.X)-detourMargin, 0), max(min(a.Y, b.Y)-detourMargin, 0)
	x1 := min(max(a.X, b.X)+detourMargin, m.Width()-1)
	y1 := min(max(a.Y, b.Y)+detourMargin, m.Height()-1)
	box := detourBox{x0: x0, y0: y0, w: x1 - x0 + 1, h: y1 - y0 + 1}
	if !box.inside(a) || !box.inside(b) {
		return nil, false
	}
	walk, ok := box.shortestWalk(m, a, b)
	if !ok {
		return nil, false
	}
	var corners []layout.Point
	for i := 0; i+1 < len(walk); {
		next := i + 1
		for j := len(walk) - 1; j > i; j-- {
			if segmentClear(m, walk[i], walk[j]) {
				next = j
				break
			}
		}
		i = next
		if i+1 < len(walk) {
			corners = append(corners, walk[i])
		}
	}
	return corners, true
}

// detourBox is the pixel box pixelDetour searches.
type detourBox struct{ x0, y0, w, h int }

func (d detourBox) inside(p layout.Point) bool {
	return p.X >= d.x0 && p.X < d.x0+d.w && p.Y >= d.y0 && p.Y < d.y0+d.h
}

func (d detourBox) at(p layout.Point) int { return (p.Y-d.y0)*d.w + p.X - d.x0 }

// shortestWalk is the 4-way BFS walk from a to b over open pixels (b
// itself allowed), both ends included.
func (d detourBox) shortestWalk(m *layout.Mask, a, b layout.Point) ([]layout.Point, bool) {
	type link struct {
		prev layout.Point
		seen bool
	}
	came := make([]link, d.w*d.h)
	came[d.at(a)] = link{a, true}
	queue := []layout.Point{a}
	for len(queue) > 0 {
		p := queue[0]
		queue = queue[1:]
		if p == b {
			break
		}
		for _, step := range [4]layout.Point{{X: 1}, {X: -1}, {Y: 1}, {Y: -1}} {
			q := layout.Point{X: p.X + step.X, Y: p.Y + step.Y}
			if d.inside(q) && !came[d.at(q)].seen && (q == b || m.Walkable(q.X, q.Y)) {
				came[d.at(q)] = link{p, true}
				queue = append(queue, q)
			}
		}
	}
	walk := []layout.Point{b}
	for p := b; p != a; {
		l := came[d.at(p)]
		if !l.seen {
			return nil, false
		}
		p = l.prev
		walk = append(walk, p)
	}
	slices.Reverse(walk)
	return walk, true
}

// elbow is the corner an axis-aligned L from a to b turns on, when the straight
// segment crosses blocked floor and one of the two L-shaped ones does not
// (pathfind/mod.rs:396-405).
func elbow(m *layout.Mask, a, b layout.Point) (layout.Point, bool) {
	if segmentClear(m, a, b) {
		return layout.Point{}, false
	}
	for _, c := range [2]layout.Point{{X: b.X, Y: a.Y}, {X: a.X, Y: b.Y}} {
		if m.Walkable(c.X, c.Y) && segmentClear(m, a, c) && segmentClear(m, c, b) {
			return c, true
		}
	}
	return layout.Point{}, false
}

// segmentClear is whether every pixel a walker passes strictly between a and b
// stands on the mask; the ends are exempt, a raw endpoint may sit in a routing
// pad (pathfind/mod.rs:409-413).
func segmentClear(m *layout.Mask, a, b layout.Point) bool {
	for p := range physics.SegmentPixels(a, b) {
		if p != a && p != b && !m.Walkable(p.X, p.Y) {
			return false
		}
	}
	return true
}

// simplifyPolyline drops each corner collinear with its adjacent corners, unless the
// merged segment would cross blocked floor its two halves step around: a walk
// truncates toward its start, so one long segment lands on other pixels than
// its halves (pathfind/mod.rs:418-440).
func simplifyPolyline(m *layout.Mask, pts []layout.Point) []layout.Point {
	if len(pts) < 3 {
		return pts
	}
	out := make([]layout.Point, 0, len(pts))
	out = append(out, pts[0])
	for i := 1; i < len(pts)-1; i++ {
		prev, here, next := out[len(out)-1], pts[i], pts[i+1]
		dxIn, dyIn := here.X-prev.X, here.Y-prev.Y
		dxOut, dyOut := next.X-here.X, next.Y-here.Y
		collinear := dxIn*dyOut == dyIn*dxOut
		crossedClean := segmentClear(m, prev, here) && segmentClear(m, here, next)
		if !collinear || (crossedClean && !segmentClear(m, prev, next)) {
			out = append(out, here)
		}
	}
	return append(out, pts[len(pts)-1])
}
