package layout

import "tuios-office/internal/scene/art"

// equipWaypoints gives every waypoint its catalog piece. It runs
// once, after every constructor has appended, so none can be missed.
func equipWaypoints(waypoints []Waypoint) {
	cat := art.BundledFurniture()
	for i := range waypoints {
		w := &waypoints[i]
		w.Piece = cat[CatalogName(w.Kind.Kind())]
	}
}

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
	if b, ok := s.MeetingRoomBounds(0); ok {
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
	return []Point{{lamp.X, SortRowAt(PivotCenter, lamp, Def(FloorLamp).Visual.H)}}
}

// Stand is where an agent's sprite renders when it visits w, coming from origin.
func (s *Scene) Stand(w *Waypoint, origin Point) Point {
	return s.StandPoint(w.Kind, w.Pos, origin, w.Facing)
}

// Approach is the route's goal cell when an agent at origin visits w. It
// returns w.Pos where there is no valid approach.
func (s *Scene) Approach(w *Waypoint, origin Point) Point {
	return s.ApproachPoint(w.Kind.Kind(), w.Pos, origin, w.Facing)
}

// SeatFoot is the cell where a walk onto w ends; false where an agent stands
// beside it.
func (s *Scene) SeatFoot(w *Waypoint) (Point, bool) {
	return SeatedFootCell(w.Kind.Kind(), w.Pos, s.Inner)
}

// DeskApproach is the route's goal cell for desk's own seat; the seat's cell
// where there is none.
func (s *Scene) DeskApproach(desk HomeDesk) Point {
	chair := DeskWalkAnchorFacing(desk.At, desk.Facing, s.Inner)
	return s.ApproachPoint(Desk, chair, chair, desk.Facing)
}
