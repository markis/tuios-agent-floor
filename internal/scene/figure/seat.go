package figure

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
)

// seat is where a figure sits or stands, with the view it takes there: the home
// desk's chair or a waypoint (sim/seat.rs Seat). pos is the cell its feet settle
// on.
type seat struct {
	desk   bool
	kind   layout.WaypointKind
	pos    layout.Point
	facing art.Facing
}

// waypointSeat is the seat of a waypoint of kind, its occupant's feet on pos
// (seat.rs Seat::at_waypoint).
func waypointSeat(kind layout.WaypointKind, pos layout.Point, facing art.Facing) seat {
	return seat{kind: kind, pos: pos, facing: facing}
}

// deskSeat is the chair of home desk d (seat.rs Seat::at_desk).
func deskSeat(d layout.HomeDesk, inner layout.Bounds) seat {
	return seat{desk: true, pos: layout.DeskWalkAnchorFacing(d.At, d.Facing, inner), facing: d.Facing}
}

// seatedFurniture is whether its occupant sits at seat height: on a couch, a
// sofa or a meeting chair (seat.rs:100-123 seated_furniture).
func (s seat) seatedFurniture() bool {
	if s.desk {
		return false
	}
	switch s.kind { //nolint:exhaustive // only these three are seats
	case layout.CouchWaypoint, layout.MeetingSofaWaypoint, layout.MeetingChairWaypoint:
		return true
	}
	return false
}

// back is whether a desk, couch or sofa seat shows its occupant from behind.
func (s seat) back() bool {
	if !s.desk && s.kind != layout.CouchWaypoint && s.kind != layout.MeetingSofaWaypoint {
		return false
	}
	return s.facing == art.North
}

// sideFlip is whether a profile seat, a meeting chair or the island, mirrors its
// occupant: the chair's art faces east and the stander's west, so they flip on
// opposite facings (seat.rs:144-149).
func (s seat) sideFlip() bool {
	if s.desk {
		return false
	}
	switch s.kind { //nolint:exhaustive // only these two have a side view
	case layout.MeetingChairWaypoint:
		return s.facing == art.West
	case layout.IslandWaypoint:
		return s.facing == art.East
	}
	return false
}

// spriteFor is what shows of base, the occupant's own front view, and whether it
// is mirrored (seat.rs:172-203 sprite_for).
func (s seat) spriteFor(base art.Piece) (art.Piece, bool) {
	if s.desk {
		if s.back() {
			return SpriteFor(base, art.North), false
		}
		return base, false
	}
	switch s.kind { //nolint:exhaustive // the rest stand, below
	case layout.CouchWaypoint, layout.MeetingSofaWaypoint:
		if s.back() {
			return art.BackCouch, false
		}
		return base, false
	case layout.MeetingChairWaypoint:
		return art.SideSeated, s.sideFlip()
	case layout.PantryWaypoint:
		return art.HoldingCoffee, false
	}
	return art.Standing, s.sideFlip()
}

// settleWalk is how the walk that settles onto or rises off this seat is seen:
// from behind, and mirrored (seat.rs:210-216 settle_walk).
func (s seat) settleWalk() (bool, bool) { //nolint:gocritic // (back, flip) as the reference has it; nonamedreturns forbids naming them
	return s.back(), s.sideFlip()
}

// sortRow is the row its occupant sorts at, for the settled figure and the walk
// that settles on it alike (seat.rs:223-230 sort_row).
func (s seat) sortRow() int {
	if s.seatedFurniture() {
		return layout.SeatedSortRow(s.pos)
	}
	return s.pos.Y
}

// renderTopLeft is where its occupant's sprite is drawn from: higher on seated
// furniture, whose sprite has no clear head to sit low under (seat.rs:234-242;
// anchors.rs:35-40, 67-72).
func (s seat) renderTopLeft() layout.Point {
	if s.seatedFurniture() {
		return layout.Point{X: max(s.pos.X-layout.CharacterSpriteW/2, 0), Y: max(s.pos.Y-layout.SeatRenderYOff, 0)}
	}
	return seatTopLeft(s.pos)
}

// settleSeat is the seat whose settle cell is cell: the first waypoint's, else the
// home desk's (seat.rs:253-268 settle_seat).
func settleSeat(scene *layout.Scene, cell layout.Point) (seat, bool) {
	for _, w := range scene.Waypoints {
		if foot, ok := layout.SeatedFootCell(w.Kind.Kind(), w.Pos, scene.Inner); ok && foot == cell {
			return waypointSeat(w.Kind, w.Pos, w.Facing), true
		}
	}
	for _, d := range scene.HomeDesks {
		if s := deskSeat(d, scene.Inner); s.pos == cell {
			return s, true
		}
	}
	return seat{}, false
}

// stepAsideDX is how far a later arrival steps aside along x, so that two at one
// stand-beside spot do not draw on top of each other: a sprite's width and a
// pixel of daylight (anchors.rs:109 STEP_ASIDE_DX).
const stepAsideDX = layout.CharacterSpriteW + 1

// rankOffsetX is how far along x the rank-th arrival at a waypoint of kind steps
// aside: none for an exclusive kind, whose slots are discrete; else the second
// to the east and the third to the west (anchors.rs:121-131
// waypoint_rank_offset_x).
func rankOffsetX(kind layout.WaypointKind, rank int) int {
	if layout.Def(kind.Kind()).Exclusive {
		return 0
	}
	switch rank {
	case 1:
		return stepAsideDX
	case 2:
		return -stepAsideDX
	}
	return 0
}
