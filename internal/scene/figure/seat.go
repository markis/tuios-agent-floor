package figure

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
)

// seat is where a figure sits or stands, with the view it takes there: the home
// desk's chair or a waypoint (sim/seat.rs Seat). piece is the catalog entry a
// waypoint's occupant rests at, nil for the desk; pos is the cell its feet
// settle on; room is the room it stands in, whose figures it seats.
type seat struct {
	desk   bool
	piece  *art.Furniture
	pos    layout.Point
	facing art.Facing
	room   *art.Room
}

// waypointSeat is the seat of waypoint w in room, its occupant's feet on w.Pos
// (seat.rs Seat::at_waypoint).
func waypointSeat(room *art.Room, w *layout.Waypoint) seat {
	return seat{piece: w.Piece, pos: w.Pos, facing: w.Facing, room: room}
}

// deskSeat is the chair of home desk d of scene (seat.rs Seat::at_desk).
func deskSeat(scene *layout.Scene, d layout.HomeDesk) seat {
	pos := layout.DeskWalkAnchorFacing(scene.Pack(), d.At, d.Facing, scene.Inner)
	return seat{desk: true, pos: pos, facing: d.Facing, room: scene.Room()}
}

// pose is the pose of a waypoint seat's piece. It panics, naming the piece, on a
// pose the office has no view for, rather than draw a figure that silently
// stands.
func (s seat) pose() art.Pose {
	switch p := s.piece.Pose; p {
	case art.PoseSit, art.PoseSide, art.PoseStand, art.PoseStandSide, art.PoseHoldCoffee:
		return p
	}
	panic("figure: " + s.piece.Name + " has a pose the office cannot seat: " + string(s.piece.Pose))
}

// seatedFurniture is whether its occupant sits at seat height: a sitter, or one
// seated in profile (seat.rs:100-123 seated_furniture).
func (s seat) seatedFurniture() bool {
	if s.desk {
		return false
	}
	p := s.pose()
	return p == art.PoseSit || p == art.PoseSide
}

// back is whether a desk seat or a sitter's seat shows its occupant from behind:
// where it faces north.
func (s seat) back() bool {
	if !s.desk && s.pose() != art.PoseSit {
		return false
	}
	return s.facing == art.North
}

// sideFlip is whether a pose in profile mirrors its occupant: the seated art
// faces east and the stander's west, so they flip on opposite facings
// (seat.rs:144-149).
func (s seat) sideFlip() bool {
	if s.desk {
		return false
	}
	switch s.pose() {
	case art.PoseSide:
		return s.facing == art.West
	case art.PoseStandSide:
		return s.facing == art.East
	case art.PoseSit, art.PoseStand, art.PoseHoldCoffee:
	}
	return false
}

// spriteFor is the pose that shows of base, the occupant's own front view, and
// whether it is mirrored (seat.rs:172-203 sprite_for).
func (s seat) spriteFor(base poseName) (poseName, bool) {
	if s.desk {
		if s.back() {
			return deskView(base, art.North), false
		}
		return base, false
	}
	switch s.pose() {
	case art.PoseSit:
		if s.back() {
			return poseBackCouch, false
		}
		return base, false
	case art.PoseSide:
		return poseSideSeated, s.sideFlip()
	case art.PoseHoldCoffee:
		return poseHoldingCoffee, false
	case art.PoseStand, art.PoseStandSide:
	}
	return poseStanding, s.sideFlip()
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
		return layout.SeatedSortRow(s.room, s.pos)
	}
	return s.pos.Y
}

// renderTopLeft is where its occupant's sprite is drawn from: higher on seated
// furniture, whose sprite has no clear head to sit low under (seat.rs:234-242;
// anchors.rs:35-40, 67-72).
func (s seat) renderTopLeft() layout.Point {
	if s.seatedFurniture() {
		return layout.Point{X: max(s.pos.X-s.room.CharacterSpriteW/2, 0), Y: max(s.pos.Y-s.room.SeatRenderYOff, 0)}
	}
	return seatTopLeft(s.room, s.pos)
}

// settleSeat is the seat whose settle cell is cell: the first waypoint's, else the
// home desk's (seat.rs:253-268 settle_seat).
func settleSeat(scene *layout.Scene, cell layout.Point) (seat, bool) {
	for i := range scene.Waypoints {
		w := &scene.Waypoints[i]
		if foot, ok := scene.SeatFoot(w); ok && foot == cell {
			return waypointSeat(scene.Room(), w), true
		}
	}
	for _, d := range scene.HomeDesks {
		if s := deskSeat(scene, d); s.pos == cell {
			return s, true
		}
	}
	return seat{}, false
}

// rankOffsetX is how far along x the rank-th arrival at piece in room steps
// aside, so that two at one stand-beside spot do not draw on top of each other:
// none where the piece is exclusive, its slots discrete; else the second a
// sprite's width and a pixel of daylight to the east and the third as far to
// the west (anchors.rs:109 STEP_ASIDE_DX, 121-131 waypoint_rank_offset_x).
func rankOffsetX(room *art.Room, piece *art.Furniture, rank int) int {
	if piece.Exclusive {
		return 0
	}
	stepAsideDX := room.CharacterSpriteW + 1
	switch rank {
	case 1:
		return stepAsideDX
	case 2:
		return -stepAsideDX
	}
	return 0
}
