package layout

import "tuios-office/internal/scene/art"

// Axis is the way a wall runs.
type Axis int

const (
	// Horizontal runs E-W.
	Horizontal Axis = iota
	// Vertical runs N-S.
	Vertical
)

// WallSegment is an interior room wall's straight run. It names its axis
// because a one-cell run, the post a door flush with its run's end leaves,
// could not say it with its ends alone.
type WallSegment struct {
	Axis Axis
	// Line is the row a horizontal run lies on, or the column of a vertical one.
	Line int
	// Start and End are its west and east, or north and south, ends, both
	// included and in order.
	Start, End int
}

// PlantItem is a placed plant.
type PlantItem struct {
	Kind PlantKind
	// Pos is its center.
	Pos Point
}

// WallDecorItem is a placed wall decoration.
type WallDecorItem struct {
	Kind WallDecor
	// Pos is its top-left.
	Pos Point
}

// PodDecorItem is a placed aisle decoration.
type PodDecorItem struct {
	Kind PodDecor
	// Pos is its center.
	Pos Point
}

// Waypoint is a named stop an agent can walk to and occupy: a lounge seat, an
// appliance or a meeting-room slot.
type Waypoint struct {
	// Pos is where the occupant stands or sits.
	Pos Point
	// kind is the stop's role in today's office, which Stand, Approach and
	// SeatFoot read its geometry by; nothing outside the layout sees it.
	kind waypointKind
	// Facing is the direction the occupant faces here: South for the
	// facing-neutral single-point waypoints, toward the table for meeting slots.
	Facing art.Facing
	// Piece is the catalog entry an agent rests at here: its dwell, pose, chat
	// and traits. It points into the shared bundled catalog; never mutate it.
	Piece *art.Furniture
	// Group is the gathering area this stop belongs to, where HasGroup. Stops
	// sharing one form one group-chitchat venue.
	Group    int
	HasGroup bool
}

// Lounge is the lounge vignette, placed as one unit: the couch, floor lamp and
// side table share one fit gate, and the aquarium carries an EXTRA
// east-clearance gate against the elevator door.
type Lounge struct {
	// CouchCenter is the center of the 3-seat couch sprite.
	CouchCenter Point
	// FloorLamp stands just east of the couch.
	FloorLamp Point
	// SideTable is on the couch's opposite (west) flank.
	SideTable Point
	// FishTank is the aquarium's center, east of the lamp against the north wall
	// band; nil when the elevator door's clearance fails.
	FishTank *Point
}

// loungeRug is the lounge rug's size.
var loungeRug = Size{22, 7}

// loungeRugDY is how far south of the couch center the lounge rug's center
// sits, so it reaches out in front of the couch.
const loungeRugDY = 3

// Rug is the rug the couch stands on, ending by groundEnd, the row the desks
// south of it start at.
func (l *Lounge) Rug(groundEnd int) Bounds {
	r := centered(Point{l.CouchCenter.X, l.CouchCenter.Y + loungeRugDY}, loungeRug)
	r.Y = min(r.Y, max(groundEnd-loungeRug.H, 0))
	return r
}

// WanderZone is an area an idle agent ambles in, with its share of the roll.
type WanderZone struct {
	Bounds Bounds
	Weight int
}

// HomeDesk is an agent's home desk.
type HomeDesk struct {
	// At is its top-left, where the pod grid places it.
	At Point
	// Facing is the way its occupant faces, the ONE authority painters and the
	// approach geometry share, so a seat is never drawn off its routed side.
	Facing art.Facing
}

// Scene is the computed office geometry for one floor: quadrant bounds, desks,
// waypoints, decor, walls and the walkability mask.
type Scene struct {
	// BufW and BufH are the canvas this layout was computed for.
	BufW, BufH int
	// Inner is the area inside the viewport's insets, where everything stands:
	// under them lie only the floor, the walls and the sky.
	Inner Bounds
	// CubicleBand is the desk-pod quadrant, the bounds enclosing the pod grid.
	CubicleBand Bounds
	// CubicleAisle is the band-width horizontal aisle at the bottom of the desk
	// pods, where the appliances stand. Corridor shares its rows, not its columns.
	CubicleAisle Bounds
	// HomeDesks are the desks, indexed floor-locally.
	HomeDesks []HomeDesk
	// Waypoints are the named stops agents walk to.
	Waypoints []Waypoint
	// Plants are the placed potted plants.
	Plants []PlantItem
	// WallDecor are the decorations on the walls (whiteboards, TVs, exit signs).
	WallDecor []WallDecorItem
	// PodDecor are the items placed in the aisles between desk pods.
	PodDecor []PodDecorItem
	// Lounge is nil when it doesn't fit.
	Lounge *Lounge
	// Door is the office entry door's top-left cell, in the window wall's last
	// slot.
	Door Point
	// DoorThreshold is the walkable cell just inside the door.
	DoorThreshold Point
	// MeetingRooms are in floor order: the index IS the Group every waypoint and
	// painter joins on.
	MeetingRooms []MeetingRoom
	// Pantry is nil on floors without one (a Dense floor's two meeting rooms).
	Pantry *PantryRoom
	// RoomWalls are the interior wall segments.
	RoomWalls []WallSegment
	// Doorways are the openings the wall resolver cut into RoomWalls: painters
	// draw door frames from these instead of re-inferring gaps from segments.
	Doorways []Doorway
	// WallPieces are RoomWalls as the mask stamps them and the painters draw
	// them, their doorways framed.
	WallPieces []WallPiece
	// TopMargin is the px above the floor taken by the north wall and window band
	// and its carpet apron.
	TopMargin int
	// Corridor is the full-width horizontal corridor below the desk pods.
	Corridor Bounds
	// WanderZones are rolled in order; the last takes what the others leave.
	WanderZones []WanderZone
	// Lamps is where each free-standing lamp's light falls from: the base row of
	// the lounge's floor lamp, where there is a lounge (lamps).
	Lamps []Point
	// Lane is the router's preferred zone, and where an amble that finds no
	// floor ends.
	Lane Bounds
	// Walkable is the per-pixel walkability mask, the surface routing runs over.
	Walkable *Mask
	// Reachable is the component an agent can route to, which approachAt
	// reads to prefer a reachable side over a merely walkable, walled-off one.
	Reachable *ReachSet
}

// WallBandH is the visible top window-wall band height in px.
func (s *Scene) WallBandH() int { return WallBandH(s.TopMargin) }

// WallSpan is the columns the north wall's windows tile.
func (s *Scene) WallSpan() Span { return WallSpan(s.Inner) }

// WindowBays is the windows this office's north wall shows, left to right:
// every slot but the door's.
func (s *Scene) WindowBays() []WindowBay {
	door := s.DoorRect()
	return WindowBays(s.WallSpan(), Span{door.X, door.Right()})
}

// DoorRect is the box the elevator door's art covers.
func (s *Scene) DoorRect() Bounds { return DoorRect(s.Door) }

// meetingRoomBounds is the bounds of meeting room id; false past the last.
func (s *Scene) meetingRoomBounds(id int) (Bounds, bool) {
	if id < 0 || id >= len(s.MeetingRooms) {
		return Bounds{}, false
	}
	return s.MeetingRooms[id].Bounds, true
}

// pantryCounterSize is the pantry counter's size, or the compact counter's on a
// floor with no pantry, where it is never consulted.
func (s *Scene) pantryCounterSize() Size {
	if s.Pantry == nil {
		return compactCounter
	}
	return s.Pantry.CounterSize
}

// standAt is where an agent's sprite renders when it visits furniture kind at
// pos (the walk goal for an obstacle, the seat cell for a seat), on the side
// nearest origin facing facing.
func (s *Scene) standAt(kind waypointKind, pos, origin Point, facing art.Facing) Point {
	return standPoint(kind, pos, s.pantryCounterSize(), s.Walkable, origin, facing, s.Reachable)
}

// approachAt is the route's goal cell when an agent at origin visits furniture
// kind at pos facing facing. Callers MUST honor its pos "no valid approach"
// sentinel: skip the furniture this cycle rather than route to it.
func (s *Scene) approachAt(kind FurnitureKind, pos, origin Point, facing art.Facing) Point {
	return approachPoint(kind, pos, facing, s.pantryCounterSize(), s.Walkable, origin, s.Reachable)
}
