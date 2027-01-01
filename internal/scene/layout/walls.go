package layout

import (
	"slices"

	"tuios-agent-floor/internal/scene/art"
)

// Request-based room walls: each room DECLARES the edges it needs enclosed plus
// the doors it wants in them; the resolver merges duplicate requests, unions
// their doors, trims vertical runs below crossing horizontal wall bodies and
// cuts the gaps. Walls are therefore a FUNCTION of the room set.
//
// Door policy is the ROOMS': a meeting room opens a centered door in its east
// (corridor) wall; the pantry opens the meeting/pantry door at 60% of the shared
// wall; two stacked meeting rooms declare NO door on their shared wall, each
// already having its own corridor door.
//
// The mask and the painters read the one WallPiece built per wall, so the ground
// they block and the glass they draw meet the same joints.

// WallThickH is the walkable footprint (and render face height) of a horizontal
// interior wall, in px.
const WallThickH = 6

// WallThickV is the thickness of a vertical interior wall, in px: its blocked
// footprint width AND its drawn width, EQUAL by design, as seen edge-on the width
// drawn IS the wall's real floor thickness. The coarse router's clearance is
// wallRoutingMarginX, stamped at mask time.
const WallThickV = 4

// wallTopOverhangPx is the north-end walk-behind overhang of a FREE vertical
// terminus (a segment whose north end is on no joint, e.g. the run below a
// door): the top rows of the glass are visual-only, so a character parked behind
// the wall's top cap is occluded by the y-sorted glass.
const wallTopOverhangPx = WallThickH

// wallDef is a linear wall's geometry policy, the wall analog of a FurnitureDef
// row: footprint within visual, the north cap visual-only, south-anchored.
type wallDef struct {
	thickness int
	// cap is the visual-only overhang toward the north. A band-connected N-S top
	// overrides it to 0.
	cap int
}

var (
	wallH = wallDef{thickness: WallThickH, cap: WallThickH}
	wallV = wallDef{thickness: WallThickV, cap: wallTopOverhangPx}
)

// doorJamb is how far a door's jamb runs along its wall: a solid post that reads
// as one without eating into the opening.
const doorJamb = 2

// wallBridgeSlackPx is how far BELOW a horizontal wall's row a vertical
// segment's north end may sit and still bridge UP to it: slack for the
// off-by-one in the WallThickH offset deriveRoomWalls applies.
const wallBridgeSlackPx = 2

// crossingHRows is the horizontal-wall rows that CROSS a vertical run at column
// x: the joints stitchVerticalWall may bridge it to.
func crossingHRows(x int, walls []WallSegment) []int {
	var rows []int
	for _, w := range walls {
		if w.Axis == Horizontal && w.Start <= x && x <= w.End {
			rows = append(rows, w.Line)
		}
	}
	return rows
}

// stitchVerticalWall stitches a vertical segment's raw ends to its joints:
//   - Top: a segment starting at topMargin is raised to the north window band so
//     no floor shows between window and wall; one sitting just below a horizontal
//     wall is bridged up to meet it.
//   - Bottom: where the vertical meets a horizontal wall it runs down by that
//     wall's thickness to fill the inside corner, else its east columns leave a
//     walkable bite out of the divider.
//
// A stitched (jointed) top differs from segTop, exactly when the walk-behind cap
// must be DROPPED (no free floor above to stand behind).
func stitchVerticalWall(segTop, segBot, topMargin, topWallH int, hRows []int) Span {
	top, bot := segTop, segBot
	if segTop == topMargin {
		top = topWallH
	} else {
		for _, hr := range hRows {
			if hr < segTop && segTop-hr <= WallThickH+wallBridgeSlackPx {
				top = hr
				break
			}
		}
	}
	if slices.Contains(hRows, segBot) {
		bot = segBot + (WallThickH - 1)
	}
	return Span{top, bot}
}

// WallPiece is one room wall as every painter draws it: where its glass stands,
// which of its ends a doorway frames and the bands it sorts in.
//
// A Horizontal one is an E-W wall seen face-on: its face rows start at Line, its
// visual-only cap rises above them, and it sorts on its face's last row, so a
// figure standing north of it paints behind the glass. A Vertical one is a N-S
// wall seen edge-on, WallThickV wide from column Line, its glass stitched to its
// joints. No band of it sorts south of its RAW south end: a stitch that runs
// down into a crossing E-W wall must not carry the sort row with it, or the
// edge-on glass paints over that wall.
type WallPiece struct {
	Axis Axis
	// Line is a horizontal wall's first face row, or a vertical one's column.
	Line int
	// Start and End are its glass's west and east, or (stitched) north and south,
	// ends, both included.
	Start, End int
	// North and South are a vertical wall's raw ends; a horizontal one has none.
	// The footprint keeps its cap only where the stitch left Start at North.
	North, South int
	// JambStart and JambEnd say which of its ends a doorway cuts.
	JambStart, JambEnd bool
}

// Visual is the box its glass fills: an E-W wall's face and the cap above it, or
// a N-S wall's stitched run.
func (p WallPiece) Visual() Rect {
	run := p.End - p.Start + 1
	if p.Axis == Horizontal {
		return Rect{Point{p.Start, max(p.Line-wallH.cap, 0)}, Size{run, wallH.cap + wallH.thickness}}
	}
	return Rect{Point{p.Line, p.Start}, Size{wallV.thickness, run}}
}

// ClearRun is the stretch of its run, in units from its visual's start, clear of
// the walls it joins: a stitched end runs into a crossing wall's box.
func (p WallPiece) ClearRun() Span {
	if p.Axis == Horizontal {
		return Span{0, p.Visual().Size.W}
	}
	end := p.End + 1
	if p.End > p.South {
		end = max(p.South-wallH.cap, 0)
	}
	return Span{p.North - p.Start, max(end, p.North) - p.Start}
}

// Jambs is the solid posts where a doorway cuts its ends. Each covers its end's
// own row or column, since the glass is endpoint-inclusive and a post short of
// it would leave a sliver of glass between post and opening; none is wider than
// the wall, which a door flush with its run's end leaves one cell long.
func (p WallPiece) Jambs() []Rect {
	box := p.Visual()
	post, far := box.Size, box.TL
	if p.Axis == Horizontal {
		post.W = min(doorJamb, box.Size.W)
		far.X += box.Size.W - post.W
	} else {
		post.H = min(doorJamb, box.Size.H)
		far.Y += box.Size.H - post.H
	}
	var jambs []Rect
	if p.JambStart {
		jambs = append(jambs, Rect{box.TL, post})
	}
	if p.JambEnd {
		jambs = append(jambs, Rect{far, post})
	}
	return jambs
}

// footprint is the rect it blocks in the walkable mask. A vertical wall keeps
// its visual-only cap only at a FREE north end: a top the stitch raised to a
// joint has no free floor behind it, so a cap there would leave a walkable notch
// between the two walls' footprints, a hole through the divider.
func (p WallPiece) footprint() Rect {
	box := p.Visual()
	capRows := 0
	if p.Axis == Horizontal {
		capRows = wallH.cap
	} else if p.Start == p.North {
		// Never eat the whole segment: a short run below a door keeps at least
		// WallThickV rows blocked, so it stays a divider and not a second opening.
		capRows = min(wallV.cap, max(box.Size.H-WallThickV, 0))
	}
	fp := Size{box.Size.W, max(box.Size.H-capRows, 0)}
	return groundRect(PivotTopLeft, box.TL, fp, box.Size, GroundStart, GroundEnd)
}

// sortBandRows is the rows of a vertical wall per sort band. A band must be no
// taller than the SHORTEST thing that can pass in front of it: one spanning both
// sides of a figure has no correct position.
const sortBandRows = 4

// SortBand is a run of a wall's rows that sort together.
type SortBand struct {
	Rows Span
	// Depth is the row they sort on.
	Depth int
}

// SortBands is the bands it sorts in among the office's pieces, north to south:
// a horizontal wall whole, on its face's last row; a vertical one cut into runs
// of at most sortBandRows, each on its own last row but never south of its raw
// south end. A long wall sorted whole on its south end paints over a figure
// beside its northern stretch.
func (p WallPiece) SortBands() []SortBand {
	box := p.Visual()
	end := box.TL.Y + box.Size.H
	step, sort := sortBandRows, p.South
	if p.Axis == Horizontal {
		step, sort = box.Size.H, p.Line+(WallThickH-1)
	}
	var bands []SortBand
	for y := box.TL.Y; y < end; y += step {
		bottom := min(y+step, end)
		bands = append(bands, SortBand{Span{y, bottom}, min(bottom-1, sort)})
	}
	return bands
}

// wallPieces is every room wall as a WallPiece under room's wall band, its
// jambs where doorways cut its ends.
func wallPieces(room *art.Room, walls []WallSegment, doorways []Doorway, topMargin int) []WallPiece {
	topWallH := WallBandH(room, topMargin)
	pieces := make([]WallPiece, 0, len(walls))
	for _, seg := range walls {
		p := WallPiece{Axis: seg.Axis, Line: seg.Line, Start: seg.Start, End: seg.End}
		if seg.Axis == Vertical {
			p.North, p.South = seg.Start, seg.End
			run := stitchVerticalWall(seg.Start, seg.End, topMargin, topWallH, crossingHRows(seg.Line, walls))
			p.Start, p.End = run.Start, run.End
		}
		// Jambs sit on the RAW cut ends: a door cut is never a stitch joint, so
		// they equal the stitched ends wherever one is framed.
		for _, d := range doorways {
			if !d.cuts(seg) {
				continue
			}
			gap := d.span(seg.Axis)
			p.JambStart = p.JambStart || gap.End == seg.Start
			p.JambEnd = p.JambEnd || gap.Start == seg.End
		}
		pieces = append(pieces, p)
	}
	return pieces
}

// Doorway is an opening the resolver CUT into a wall run. Its axis is implicit:
// equal X ends are a vertical wall's doorway (the span is in y), else a
// horizontal one's.
type Doorway struct {
	Start, End Point
}

// cuts reports whether the doorway lies on the segment's line.
func (d Doorway) cuts(seg WallSegment) bool {
	if seg.Axis == Horizontal {
		return d.Start.Y == seg.Line && d.End.Y == seg.Line
	}
	return d.Start.X == seg.Line && d.End.X == seg.Line
}

// span is its two ends along an axis.
func (d Doorway) span(axis Axis) Span {
	if axis == Horizontal {
		return Span{d.Start.X, d.End.X}
	}
	return Span{d.Start.Y, d.End.Y}
}

// doorGap is the doorway width in ABSOLUTE pixels, NOT a percentage, which
// shrinks to nothing on a small terminal and disconnects the room. The cuts are
// endpoint-inclusive, so the opening is one narrower.
const doorGap = 14

// Where along its wall run a door sits, in percent of the run's length from its
// start.
const (
	meetingDoorPct = 50
	pantryDoorPct  = 60
)

// wallRequest is one straight enclosure run a room asks for, with its doors.
type wallRequest struct {
	run   WallSegment
	doors []int
}

// deriveRoomWalls derives every interior wall from the rooms themselves. The
// pantry is only its BOUNDS, nil without one: the wall pass runs before the
// island is placed.
func deriveRoomWalls(rooms []MeetingRoom, pantry *Bounds) ([]WallSegment, []Doorway) {
	southOf := func(b Bounds) WallSegment { run, _ := edgeOf(b, art.South); return run }
	northOf := func(b Bounds) WallSegment { run, _ := edgeOf(b, art.North); return run }
	var requests []wallRequest
	for i, room := range rooms {
		b := room.Bounds
		east, _ := edgeOf(b, art.East)
		requests = append(requests, wallRequest{
			run:   east,
			doors: []int{meetingDoorPct},
		})
		belowMeeting := i+1 < len(rooms) && stacked(b, rooms[i+1].Bounds)
		belowPantry := pantry != nil && stacked(b, *pantry)
		if belowMeeting || belowPantry {
			requests = append(requests, wallRequest{run: southOf(b)})
		}
		if i > 0 && stacked(rooms[i-1].Bounds, b) { //nolint:gosec // i > 0 guards rooms[i-1]
			// Meeting to meeting: solid, no door.
			requests = append(requests, wallRequest{run: northOf(b)})
		}
	}
	if pantry != nil {
		for _, room := range rooms {
			if stacked(room.Bounds, *pantry) {
				requests = append(requests, wallRequest{run: northOf(*pantry), doors: []int{pantryDoorPct}})
				break
			}
		}
		// No east wall request AT ALL: the counter is the pantry's boundary.
	}
	return resolveWalls(requests)
}

// edgeOf is the wall run along side of the box b: a north or south one on its
// first row or the row past its last, a west or east one on its first column
// or the column past its last; false for a side that is none of the four.
func edgeOf(b Bounds, side art.Facing) (WallSegment, bool) {
	switch side {
	case art.North:
		return WallSegment{Horizontal, b.Y, b.X, b.Right()}, true
	case art.South:
		return WallSegment{Horizontal, b.Bottom(), b.X, b.Right()}, true
	case art.West:
		return WallSegment{Vertical, b.X, b.Y, b.Bottom()}, true
	case art.East:
		return WallSegment{Vertical, b.Right(), b.Y, b.Bottom()}, true
	}
	return WallSegment{}, false
}

// reachCanvasEdge runs on to the canvas's edge each wall that runs to the
// floor's south or west edge, inner's: the strips under the insets are floor
// inside the rooms.
func reachCanvasEdge(walls []WallSegment, inner Bounds, canvasH int) {
	for i := range walls {
		switch w := &walls[i]; {
		case w.Axis == Vertical && w.End == inner.Bottom():
			w.End = canvasH
		case w.Axis == Horizontal && w.Start == inner.X:
			w.Start = 0
		}
	}
}

// stacked reports whether below sits directly under above (same column, touching
// edges).
func stacked(above, below Bounds) bool {
	return below.Y == above.Bottom() && below.X == above.X && below.W == above.W
}

func resolveWalls(requests []wallRequest) ([]WallSegment, []Doorway) {
	// Merge duplicate collinear runs, unioning their doors. Runs that merely TOUCH
	// end-to-end stay SEPARATE so each keeps its own door (two stacked meeting
	// rooms' east walls touch at the split line but are two walls with two
	// corridor doors).
	var merged []wallRequest
next:
	for _, req := range requests {
		for i := range merged {
			if merged[i].run == req.run {
				merged[i].doors = append(merged[i].doors, req.doors...)
				continue next
			}
		}
		merged = append(merged, req)
	}

	// Trim: a vertical run STARTING on a horizontal wall's line begins below that
	// wall's stamped body instead, as starting inside it would double-stamp and
	// de-sync the stitch-up tolerance, which is defined AS WallThickH. Only a wall
	// that reaches the run's column trims it.
	for i := range merged {
		v := &merged[i].run
		if v.Axis != Vertical {
			continue
		}
		for _, h := range merged {
			if h.run.Axis == Horizontal && h.run.Line == v.Start && h.run.Start <= v.Line && v.Line <= h.run.End {
				v.Start += WallThickH
				break
			}
		}
	}

	// Vertical runs first: the render and mask order.
	var walls []WallSegment
	var doorways []Doorway
	for _, axis := range []Axis{Vertical, Horizontal} {
		for _, req := range merged {
			if req.run.Axis == axis {
				walls, doorways = emitWall(req, walls, doorways)
			}
		}
	}
	return walls, doorways
}

// emitWall cuts the run's door gap and adds the wall left on each side of it. A
// run takes one door at most, the first: a second would need its own cut.
func emitWall(req wallRequest, walls []WallSegment, doorways []Doorway) ([]WallSegment, []Doorway) {
	run := req.run
	if len(req.doors) == 0 {
		return append(walls, run), doorways
	}
	center := run.Start + Pct(max(run.End-run.Start, 0), req.doors[0])
	// Clamped into the run, so a door as wide as its run leaves a one-cell post at
	// each end to frame it.
	from := max(center-doorGap/2, 0, run.Start)
	to := min(center+doorGap/2, run.End)
	door := Doorway{Point{run.Line, from}, Point{run.Line, to}}
	if run.Axis == Horizontal {
		door = Doorway{Point{from, run.Line}, Point{to, run.Line}}
	}
	return append(walls,
		WallSegment{run.Axis, run.Line, run.Start, from},
		WallSegment{run.Axis, run.Line, to, run.End}), append(doorways, door)
}
