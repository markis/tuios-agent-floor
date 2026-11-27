package layout

import "tuios-office/internal/scene/art"

// equipWaypoints gives every waypoint its catalog piece and its group. It runs
// once, after every constructor has appended, so none can be missed.
func equipWaypoints(waypoints []Waypoint) {
	cat := art.BundledFurniture()
	for i := range waypoints {
		w := &waypoints[i]
		w.Piece = cat[CatalogName(w.Kind.Kind())]
		w.Group, w.HasGroup = w.RoomID, w.HasRoom
	}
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
