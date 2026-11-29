package layout

import (
	"cmp"
	"fmt"
	"slices"

	"tuios-agent-floor/internal/scene/art"
)

// Lifting today's office: the plain floor one of Compute's scenes is, as Build
// takes it, so that an office Build makes can be held to today's and written as
// a layout file.

// The regions a lifted floor names: the lane, the desks' band, the pantry, each
// meeting room, and the strip under the windows.
const (
	laneRegion    = "lane"
	desksRegion   = "desks"
	pantryRegion  = "pantry"
	windowRegion  = "window"
	meetingPrefix = "meeting-"
)

func meetingRegion(i int) string { return fmt.Sprintf("%s%d", meetingPrefix, i) }

// Lift is the plain floor s is an office of: every desk, placed piece, region,
// walled edge, finish and blocked box Compute laid on it, as Build takes them.
// s is one of Compute's scenes, and the floor names its pack's entries; no
// scene, or one with no pack to name entries of, lifts to no floor.
//
// It says what today's Floor can say, and as nearly as it allows what it can't:
// Differences(s, Build(Lift(s))) is what is left. The pane is s's, its insets
// where s's inner area lies. The desks are s's, after the north-desk demotion
// and already cut to any cap Compute was given, so the floor seats them all
// (MaxDesks nil). Each piece stands where today's art does, pinned by its
// entry's pivot (today's counter and coat rack are pinned elsewhere; their art
// lands in the same box), in today's roster order but for the stops, which keep
// the order of today's waypoints. The lounge couch sorts south of its sitters,
// at its art's south row. A notice board hangs on the band. The plants and the
// wall decor that stands on the floor drop in the order Compute's ladder drops
// them. The regions are the lane, each wander zone with its weight (the strip
// standing in for a missing room is a region of its own over the same box) and
// each meeting room, which gathers. The walls are each room's, as
// deriveRoomWalls asks for them. The finishes are the runner, the doormats and
// the pantry's mats, lying flat, and the meeting rooms' and the lounge's rugs,
// which sort among the pieces where today's do. The blocked boxes are the
// ground today's mask blocks under a seat, which Build leaves to its body.
func Lift(s *Scene) *Floor {
	if s == nil || s.pack == nil {
		return nil
	}
	return &Floor{
		Pack: s.pack,
		Viewport: Viewport{
			Size:   Size{s.BufW, s.BufH},
			Insets: Insets{Top: s.Inner.Y, Right: s.BufW - s.Inner.Right(), Bottom: s.BufH - s.Inner.Bottom(), Left: s.Inner.X},
		},
		Desks:    slices.Clone(s.HomeDesks),
		Pieces:   liftPieces(s),
		Regions:  liftRegions(s),
		Walls:    liftWalls(s),
		Finishes: liftFinishes(s),
		Blocked:  seatGrounds(s),
		Lane:     laneRegion,
	}
}

// liftPieces is every piece s stands on its floor or hangs on its wall, in
// today's roster order, but for the stops among them, which take the stops'
// places in that order in the order of today's waypoints, whose indexes walks
// keep.
func liftPieces(s *Scene) []Placed {
	pieces := rosterPieces(s)
	var slots []int
	var stops []Placed
	for i, p := range pieces {
		if len(p.rests(s.pack, s.TopMargin)) > 0 {
			slots = append(slots, i)
			stops = append(stops, p)
		}
	}
	slices.SortStableFunc(stops, func(a, b Placed) int { return cmp.Compare(waypointIndex(s, a), waypointIndex(s, b)) })
	for k, i := range slots {
		pieces[i] = stops[k]
	}
	return pieces
}

// waypointIndex is the index of the waypoint of s that is p's first rest, or
// one past the last where none is.
func waypointIndex(s *Scene, p Placed) int {
	first := p.rests(s.pack, s.TopMargin)[0]
	if i := slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Pos == first.Pos && w.Piece == first.Piece }); i >= 0 {
		return i
	}
	return len(s.Waypoints)
}

// rosterPieces is the pieces of s in the order roster lists their fixtures:
// the meeting sofas and tables, the pantry's island, cooler and bin, the
// lounge's couch and side table, the stations, the pod decor, the plants, the
// floor lamp, the meeting chairs, the fish tank, the coat racks, the wall decor
// and the notice boards. The exit sign is the engine's, which Build hangs
// itself; the desks, their cabinets and chairs come from the desks.
func rosterPieces(s *Scene) []Placed {
	l := pieceList{pack: s.pack}
	l.meetingTrios(s.MeetingRooms)
	l.pantry(s.Pantry)
	if lo := s.Lounge; lo != nil {
		// Facing the windows, its back to us, sorting at its art's south row with
		// its sitters over it.
		l.add(loungeCouchEntry, lo.CouchCenter, art.North).SortSouth = true
		l.add(CatalogName(LoungeSideTable), lo.SideTable, art.South)
	}
	l.stations(s)
	for _, d := range s.PodDecor {
		l.add(CatalogName(d.Kind.Kind()), d.Pos, art.South)
	}
	for _, p := range s.Plants {
		// Compute's ladder drops the aisle's plants first, the others last.
		rank := 3
		if plantGroundInBounds(s.pack, p, s.CubicleAisle) {
			rank = 1
		}
		l.add(CatalogName(p.Kind.Kind()), p.Pos, art.South).Optional = rank
	}
	if lo := s.Lounge; lo != nil {
		l.add(CatalogName(FloorLamp), lo.FloorLamp, art.South)
	}
	for _, w := range s.Waypoints {
		if w.Piece.Name == CatalogName(MeetingChair) {
			l.add(w.Piece.Name, w.Pos, w.Facing)
		}
	}
	if lo := s.Lounge; lo != nil && lo.FishTank != nil {
		l.add(CatalogName(FishTank), *lo.FishTank, art.South)
	}
	for _, r := range s.MeetingRooms {
		if pole, ok := r.CoatRackPos(s.pack); ok {
			// Pinned by its corner, where today's roster pins it by its pole top.
			b := CoatRackRectAt(s.pack, pole)
			l.add(coatRackEntry, Point{b.X, b.Y}, art.South)
		}
	}
	l.wallDecor(s)
	return l.pieces
}

// pieceList is pieces being lifted, in order, each an entry of pack's catalog.
type pieceList struct {
	pack   *art.Pack
	pieces []Placed
}

// add appends the piece of the entry called name, its pivot at at, facing
// facing, and returns it to be given what else it has.
func (l *pieceList) add(name string, at Point, facing art.Facing) *Placed {
	l.pieces = append(l.pieces, Placed{Piece: catalogEntry(l.pack, name), At: at, Facing: facing})
	return &l.pieces[len(l.pieces)-1]
}

// meetingTrios adds each room's two sofas, each facing its table, then each
// room's table.
func (l *pieceList) meetingTrios(rooms []MeetingRoom) {
	for _, r := range rooms {
		if r.Trio == nil {
			continue
		}
		for _, sofa := range r.Trio.Sofas {
			// We see the back of the sofa south of the table.
			facing := art.South
			if sofa.Y >= r.Trio.Table.Y {
				facing = art.North
			}
			l.add(CatalogName(MeetingSofaBody), sofa, facing)
		}
	}
	for _, r := range rooms {
		if r.Trio != nil {
			l.add(CatalogName(MeetingTable), r.Trio.Table, art.South)
		}
	}
}

// pantry adds the pantry's kitchen island, water cooler and trash bin, where
// it has them.
func (l *pieceList) pantry(p *PantryRoom) {
	if p == nil {
		return
	}
	if p.KitchenIsland != nil {
		l.add(CatalogName(KitchenIsland), *p.KitchenIsland, art.South)
	}
	if b, ok := p.WaterCoolerRect(l.pack); ok {
		l.add(waterCoolerEntry, Point{b.X, b.Y}, art.South)
	}
	if b, ok := p.TrashBinRect(l.pack); ok {
		l.add(trashBinEntry, Point{b.X, b.Y}, art.South)
	}
}

// stations adds each waypoint of s that is furniture of its own, in waypoint
// order: the pantry counter, the vending machine, the printer and the snack
// shelf, each facing as its waypoint does.
func (l *pieceList) stations(s *Scene) {
	for _, w := range s.Waypoints {
		station, ok := stations[w.Piece.Name]
		switch {
		case !ok:
		case station != StationPantryCounter:
			l.add(w.Piece.Name, w.Pos, w.Facing)
		case s.Pantry != nil:
			// Pinned by its corner, where today's roster pins it by its middle.
			if b, ok := s.Pantry.CounterRect(s.pack); ok {
				l.add(w.Piece.Name, Point{b.X, b.Y}, w.Facing)
			}
		}
	}
}

// wallDecor adds the wall decor of s but the exit sign, which is the engine's,
// then each meeting room's notice board, which hangs on the band.
func (l *pieceList) wallDecor(s *Scene) {
	for _, d := range s.WallDecor {
		if d.Kind == WallExitSign {
			continue
		}
		p := l.add(d.Kind.entry(), d.Pos, art.South)
		// The whiteboard stands in the aisle; the rest hang on the wall.
		p.OnWall = d.Kind != WallWhiteboard
		// Compute's ladder drops what stands on the floor after the aisle's plants.
		if d.Kind.StandsOnFloor(s.pack) {
			p.Optional = 2
		}
	}
	for i := range s.MeetingRooms {
		if b, ok := s.noticeBoardRect(i); ok {
			l.add(noticeBoardEntry, Point{b.X, b.Y}, art.South).OnBand = true
		}
	}
}

// liftRegions is each wander zone of s as a region with its weight, in their
// order, named for the box it is (the lane, the desks' band, the pantry, a
// meeting room, else the strip under the windows; a box a second time, the
// strip standing in for a missing room, numbered); then the lane, the pantry
// and each meeting room where no zone named them. Every meeting room gathers.
func liftRegions(s *Scene) []Region {
	named := func(b Bounds) string {
		switch {
		case b == s.Corridor:
			return laneRegion
		case b == s.CubicleBand:
			return desksRegion
		case s.Pantry != nil && b == s.Pantry.Bounds:
			return pantryRegion
		}
		for i, r := range s.MeetingRooms {
			if b == r.Bounds {
				return meetingRegion(i)
			}
		}
		return windowRegion
	}
	var regions []Region
	has := func(name string) bool {
		return slices.ContainsFunc(regions, func(r Region) bool { return r.Name == name })
	}
	for _, z := range s.WanderZones {
		name := named(z.Bounds)
		for n := 2; has(name); n++ {
			name = fmt.Sprintf("%s-%d", named(z.Bounds), n)
		}
		regions = append(regions, Region{Name: name, Bounds: z.Bounds, Wander: z.Weight})
	}
	if !has(laneRegion) {
		regions = append(regions, Region{Name: laneRegion, Bounds: s.Corridor})
	}
	if s.Pantry != nil && !has(pantryRegion) {
		regions = append(regions, Region{Name: pantryRegion, Bounds: s.Pantry.Bounds})
	}
	for i, r := range s.MeetingRooms {
		if k := slices.IndexFunc(regions, func(g Region) bool { return g.Name == meetingRegion(i) }); k >= 0 {
			regions[k].Gather = true
			continue
		}
		regions = append(regions, Region{Name: meetingRegion(i), Bounds: r.Bounds, Gather: true})
	}
	return regions
}

// liftWalls is the walled edges of s's rooms, each with its door, in the order
// deriveRoomWalls asks for them: each meeting room's east wall with its door to
// the corridor, its south wall where a room lies below it and its north wall,
// solid, where a meeting room lies above it; then the pantry's north wall with
// its door, where a meeting room lies above it.
func liftWalls(s *Scene) []WallEdge {
	var walls []WallEdge
	rooms := s.MeetingRooms
	for i, r := range rooms {
		name := meetingRegion(i)
		walls = append(walls, WallEdge{Region: name, Side: art.East, Doors: []int{meetingDoorPct}})
		belowMeeting := i+1 < len(rooms) && stacked(r.Bounds, rooms[i+1].Bounds)
		belowPantry := s.Pantry != nil && stacked(r.Bounds, s.Pantry.Bounds)
		if belowMeeting || belowPantry {
			walls = append(walls, WallEdge{Region: name, Side: art.South})
		}
		if i > 0 && stacked(rooms[i-1].Bounds, r.Bounds) {
			walls = append(walls, WallEdge{Region: name, Side: art.North})
		}
	}
	if p := s.Pantry; p != nil && slices.ContainsFunc(rooms, func(r MeetingRoom) bool { return stacked(r.Bounds, p.Bounds) }) {
		walls = append(walls, WallEdge{Region: pantryRegion, Side: art.North, Doors: []int{pantryDoorPct}})
	}
	return walls
}

// liftFinishes is what s lays flat, in roster order: the runner over the
// corridor, each meeting room's doormat, the pantry's entry mat and the
// island's bar mat, which lie as backdrops, then each meeting room's rug, sorted
// at its top row, and the lounge's, sorted where today's sorts, under its couch.
func liftFinishes(s *Scene) []Finish {
	var out []Finish
	add := func(name string, b Bounds) *Finish {
		out = append(out, Finish{Piece: catalogEntry(s.pack, name), Bounds: b})
		return &out[len(out)-1]
	}
	add(runnerEntry, s.Corridor)
	for _, r := range s.MeetingRooms {
		if mat, ok := s.doormat(r); ok {
			add(doormatEntry, mat)
		}
	}
	if mat, ok := s.pantryEntryMat(); ok {
		add(areaRugEntry, mat)
	}
	if mat, ok := s.islandBarMat(); ok {
		add(areaRugEntry, mat)
	}
	for _, r := range s.MeetingRooms {
		if r.Trio != nil {
			add(areaRugEntry, r.Trio.Rug(s.Corridor.Y)).Sorted = true
		}
	}
	if l := s.Lounge; l != nil {
		groundEnd := s.Inner.Bottom()
		for _, d := range s.HomeDesks {
			groundEnd = min(groundEnd, d.At.Y)
		}
		rug := add(areaRugEntry, l.Rug(groundEnd))
		// Today's sorts loungeRugZLead rows north of the couch's middle: fewer
		// north of its own top row where the desks clamp it north.
		rug.Sorted, rug.Lead = true, rug.Bounds.Y-max(l.CouchCenter.Y-loungeRugZLead, 0)
	}
	return out
}

// seatGrounds is the ground today's mask blocks under each seat with a
// footprint of its own (the lounge couch's), padded as the mask pads it:
// Compute stamps every waypoint's piece, where Build stamps a body and leaves
// its seats, which have no art, unstamped.
func seatGrounds(s *Scene) []Bounds {
	var out []Bounds
	for _, w := range s.Waypoints {
		e := w.Piece
		if e == nil || len(e.Seats) > 0 || e.HasArt() {
			continue
		}
		def := defOf(e)
		if g, ok := def.groundRect(PivotCenter, w.Pos); ok {
			out = append(out, padded(Bounds{g.TL.X, g.TL.Y, g.Size.W, g.Size.H}, def.Pad))
		}
	}
	return out
}
