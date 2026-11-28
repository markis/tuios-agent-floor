package layout

// The wander zones' shares of the roll, and the window strip's height
// (pose/pure.rs:202-215).
const (
	windowStripH       = 10
	aimlessWindowPct   = 30
	aimlessPantryPct   = 25
	aimlessCorridorPct = 20
	aimlessCubiclePct  = 15
	aimlessMeetingPct  = 10
)

// wanderZones is where an idle agent on s ambles: the strip under the windows,
// the pantry, the corridor, the desk pods and the first meeting room. A floor
// with no pantry or no meeting room ambles in the strip instead.
func wanderZones(s *Scene) []WanderZone {
	strip := Bounds{s.CubicleBand.X, s.TopMargin + 1, s.CubicleBand.W, windowStripH}
	pantry, meeting := strip, strip
	if s.Pantry != nil {
		pantry = s.Pantry.Bounds
	}
	if b, ok := s.meetingRoomBounds(0); ok {
		meeting = b
	}
	return []WanderZone{
		{strip, aimlessWindowPct},
		{pantry, aimlessPantryPct},
		{s.Corridor, aimlessCorridorPct},
		{s.CubicleBand, aimlessCubiclePct},
		{meeting, aimlessMeetingPct},
	}
}

// lamps is where each lamp on s throws its light from: the row its sprite stands
// on. Only the lounge's floor lamp is placed today.
func lamps(s *Scene) []Point {
	if s.Lounge == nil {
		return nil
	}
	lamp := s.Lounge.FloorLamp
	return []Point{{lamp.X, SortRowAt(PivotCenter, lamp, Def(s.pack, FloorLamp).Visual.H)}}
}

// Stand is where an agent's sprite renders when it visits w, coming from origin:
// the walk goal beside an obstacle, the seat itself for a piece it occupies.
func (s *Scene) Stand(w *Waypoint, origin Point) Point {
	return standPoint(defOf(w.Piece), w.Pos, s.Walkable, origin, w.Facing, s.Reachable)
}

// Approach is the route's goal cell when an agent at origin visits w. It
// returns w.Pos where there is no valid approach.
func (s *Scene) Approach(w *Waypoint, origin Point) Point {
	return approachPoint(defOf(w.Piece), w.Pos, w.Facing, s.Walkable, origin, s.Reachable)
}

// SeatFoot is the cell where a walk onto w ends; false where an agent stands
// beside it.
func (s *Scene) SeatFoot(w *Waypoint) (Point, bool) {
	return seatedFootCell(s.Room(), w.Piece, w.Pos)
}

// DeskApproach is the route's goal cell for desk's own seat; the seat's cell
// where there is none.
func (s *Scene) DeskApproach(desk HomeDesk) Point {
	chair := DeskWalkAnchorFacing(s.pack, desk.At, desk.Facing, s.Inner)
	return approachPoint(DeskFurnitureDef(s.pack), chair, desk.Facing, s.Walkable, chair, s.Reachable)
}
