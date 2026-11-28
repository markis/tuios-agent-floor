package layout

import "tuios-office/internal/scene/art"

// Room aggregates: ONE seam per enclosed room, its bounds PLUS what it owns (the
// meeting trio, the pantry's counter and island).
//
// Deliberately NOT rooms: the free-standing whiteboard (corridor-level) and
// interior plants, as a padded plant inside a room's walkable strips disconnects
// the door gap.

// MeetingTrio is one meeting room's furniture: exactly 2 sofas and 1 table.
type MeetingTrio struct {
	// Sofas are the two sofa centers, north then south.
	Sofas [2]Point
	// Table is the table center, midway between the two sofas.
	Table Point
}

// meetingRugW is a meeting rug's width.
const meetingRugW = 18

// meetingRugOverhang is how far a meeting rug runs past the two sofa centers,
// both ends together.
const meetingRugOverhang = 8

// Rug is the rug under this trio's table, reaching from sofa to sofa but no
// further than the table's distance to groundEnd, the row the ground ends at
// (plus the same overhang): a trio by the south edge shortens its rug, still
// centered on the table.
func (t MeetingTrio) Rug(groundEnd int) Bounds {
	h := min(
		max(t.Sofas[1].Y-t.Sofas[0].Y, 0)+meetingRugOverhang,
		max(groundEnd-t.Table.Y, 0)+meetingRugOverhang,
	)
	return centered(t.Table, Size{meetingRugW, h})
}

// MeetingRoom is a meeting room: its bounds plus the trio it hosts. Its index in
// Scene.MeetingRooms IS the Group every waypoint and painter joins on, so the
// slice must never be compacted or reordered.
type MeetingRoom struct {
	Bounds Bounds
	// Trio is nil when the room is too small to fit it (bare floor; the room still
	// exists to hold its Group).
	Trio *MeetingTrio
}

// meetingChairTableDX is the horizontal offset of each head-of-table chair from
// the table center, mirrored.
const meetingChairTableDX = 9

// CoatHookDX is the columns from a coat rack's pole to a coat hook.
const CoatHookDX = 1

// CoatW is a coat's width, hanging outward from its hook.
const CoatW = 2

// CoatRackBaseDY is the rows from a coat rack's pole top to its base, the row it
// y-sorts at.
const CoatRackBaseDY = 11

// CoatRackRectAt is the box a coat rack whose pole top is pos is drawn in, its
// catalog size centered on the pole: the one authority for its painter, its
// sort row, its hover box and the chair-clearance gate.
func CoatRackRectAt(pos Point) Bounds {
	size := visualOf(coatRackEntry)
	return Bounds{max(pos.X-size.W/2, 0), pos.Y, size.W, size.H}
}

// CoatRackPos is the coat rack's pole top beside the corridor door (east wall,
// room-center row); false for a room too small for it, or a fitted one too
// narrow for the rack's coats to clear the east chair and its sitter.
func (r MeetingRoom) CoatRackPos() (Point, bool) {
	// Rows from the room-center row down to the rack's base.
	const baseBelowMid = 3
	b := r.Bounds
	if b.W <= 20 {
		return Point{}, false
	}
	pos := Point{b.Right() - 5, b.Y + b.H/2 + baseBelowMid - CoatRackBaseDY}
	if pos.Y < 0 {
		return Point{}, false
	}
	if r.Trio != nil {
		// The seated sprite shares the chair body's east edge, so the body's reach IS
		// the sitter's reach. A rack and chair exactly adjacent keep the rack.
		chairEastReach := r.Trio.Table.X + meetingChairTableDX + Def(MeetingChair).Visual.W/2
		if CoatRackRectAt(pos).X <= chairEastReach {
			return Point{}, false
		}
	}
	return pos, true
}

// trioFitH is the minimum room height that fits the sofa/table trio: the fit
// gate AND the floor of the meeting/pantry split. It prices the TABLE between
// the sofas, not just the two sofa bodies: with both sofa clamps bound the
// centered table's ground would otherwise clip both.
func trioFitH() int {
	sofa := Def(MeetingSofaBody)
	return sofa.Visual.H*2 + sofa.Footprint.H + Def(MeetingTable).Footprint.H
}

// placeTrio places the sofa/table trio inside bounds (the caller gates on
// roomFitsFurniture first).
//
// Sofas sit SYMMETRICALLY about the room mid-line (20%/80%) so each gets equal
// front clearance to the centered table. dense picks the north-sofa floor: a
// NON-dense room (room 0) sits above the wall band's walkable carpet apron, so
// its sofa may tuck to half its height; the DENSE room (room 1) sits under the
// glass divider, so its sofa needs a full height for its ground to clear the
// wall. Room 0 always has a room stacked below, whose wall's cap rises into its
// south rows, so its south sofa ends above the cap, clear of the doorway cut
// there.
func placeTrio(b Bounds, dense bool) MeetingTrio {
	sofaH := Def(MeetingSofaBody).Visual.H
	northFloor, southFloor := sofaH/2, wallH.cap+(sofaH+1)/2
	if dense {
		northFloor, southFloor = sofaH, sofaH
	}
	cx := b.X + b.W/2
	northY := max(b.Y+Pct(b.H, 20), b.Y+northFloor)
	southY := min(b.Y+Pct(b.H, 80), b.Y+max(b.H-southFloor, 0))
	return MeetingTrio{
		Sofas: [2]Point{{cx, northY}, {cx, southY}},
		Table: Point{cx, (northY + southY) / 2},
	}
}

// DoormatRect is the entrance doormat's sprite box (a bordered rug on the
// cubicle side, one clear column east of the room's east wall); false for a room
// too narrow.
func (r MeetingRoom) DoormatRect() (Bounds, bool) {
	b := r.Bounds
	if b.W <= 10 {
		return Bounds{}, false
	}
	return Bounds{b.Right() + 1, b.Y + b.H/2 - 2, 4, 5}, true
}

// sofaEastDrainEdge is the east edge past which the wall-band bookshelf must
// drain to clear the sofa's padded ground, read from the REAL placed sofa; false
// for a bare room.
func (r MeetingRoom) sofaEastDrainEdge() (int, bool) {
	if r.Trio == nil {
		return 0, false
	}
	return Def(MeetingSofaBody).eastOfPaddedGround(PivotCenter, r.Trio.Sofas[0])
}

// The counter's two sizes, its two catalog entries' visuals. The compact one is
// the fallback for a pantry too narrow for the large; only today's office lays
// it out, so it is read on each call rather than as the package starts.
var largeCounter = visualOf(CatalogName(Pantry))

func compactCounter() Size { return visualOf(pantryCounterSmallEntry) }

// PantryCounterLargeW is the counter width that marks the LARGE (detailed
// kitchen) pantry sprite; consumers test for at least it.
var PantryCounterLargeW = largeCounter.W

// pantryCounterEntry is the catalog entry of a counter w px wide: the large one
// from PantryCounterLargeW up, as PantryCounterPiece picks its sprite.
func pantryCounterEntry(w int) string {
	if w >= PantryCounterLargeW {
		return CatalogName(Pantry)
	}
	return pantryCounterSmallEntry
}

// pantryCounterPieces is the pantry counter pieces, compact then large.
var pantryCounterPieces = [2]art.Piece{art.PantrySmall, art.Pantry}

// PantryCounterPiece is the pantry counter piece for a counter w px wide.
func PantryCounterPiece(w int) art.Piece {
	if w >= PantryCounterLargeW {
		return pantryCounterPieces[1]
	}
	return pantryCounterPieces[0]
}

// waterCooler is the water cooler's size.
var waterCooler = visualOf(waterCoolerEntry)

// trashBin is the trash bin's size.
var trashBin = visualOf(trashBinEntry)

// PantryRoom is the pantry: its bounds plus what it owns.
type PantryRoom struct {
	Bounds Bounds
	// CounterSize is the size of the counter sprite, which the painter reads to
	// pick the sprite.
	CounterSize Size
	// KitchenIsland is the island body's center; nil when the room can't host it
	// clear of walls and counter.
	KitchenIsland *Point
}

// pantryCounterYPct is the vertical position of the pantry counter as a percent
// of the room height: the island clamp, the counter's own placement and
// pantryContentFitH's inverse all read it.
func pantryCounterYPct(counterW int) int {
	if counterW >= PantryCounterLargeW {
		return 65
	}
	return 60
}

// pantryCounterCenterY is the y of the counter's blocked center line inside a
// room of bounds b.
func pantryCounterCenterY(b Bounds, counter Size) int {
	return b.Y + Pct(b.H, pantryCounterYPct(counter.W))
}

// pantryCounterNorth is the counter sprite's top less an ObstaclePadPx margin:
// the anti-merge ceiling the island body and the snack shelf sit clear of, not a
// row the mask blocks.
func pantryCounterNorth(b Bounds, counter Size) int {
	return max(pantryCounterCenterY(b, counter)-(counter.H/2+ObstaclePadPx), 0)
}

// pantryCounterCenter is the counter's center in a room of bounds b; false for a
// room no wider than the counter: refuse rather than force.
func pantryCounterCenter(b Bounds, counter Size) (Point, bool) {
	halfW := counter.W / 2
	minX, maxX := b.X+halfW, b.X+max(b.W-(halfW+1), 0)
	if minX > maxX {
		return Point{}, false
	}
	x := b.X + Pct(b.W, 60)
	if counter.W >= PantryCounterLargeW {
		x = b.X + b.W/2
	}
	return Point{clamp(x, minX, maxX), pantryCounterCenterY(b, counter)}, true
}

// clamp is v held within lo to hi.
func clamp(v, lo, hi int) int { return min(max(v, lo), hi) }

// CounterRect is the counter's sprite box; false in a room too narrow for it.
func (p PantryRoom) CounterRect() (Bounds, bool) {
	c, ok := pantryCounterCenter(p.Bounds, p.CounterSize)
	if !ok {
		return Bounds{}, false
	}
	return centered(c, p.CounterSize), true
}

// offTheCounter is r, or r slid out past the counter's nearer end when the
// counter's art would cover it; false when that leaves the room.
func (p PantryRoom) offTheCounter(r Bounds) (Bounds, bool) {
	counter, ok := p.CounterRect()
	if !ok || !counter.Overlaps(r) {
		return r, true
	}
	b := p.Bounds
	// pantryCounterCenter keeps the counter inside the room's columns, so each
	// side's one limit is the floor between its end and the room's edge.
	if r.X+r.W/2 < counter.X+counter.W/2 {
		if counter.X-b.X < r.W {
			return Bounds{}, false
		}
		r.X = counter.X - r.W
		return r, true
	}
	if b.Right()-counter.Right() < r.W {
		return Bounds{}, false
	}
	r.X = counter.Right()
	return r, true
}

// pantryContentFitH is the room height at which the pantry can actually HOST its
// content, the inverse of the island's y-clamps. It takes no bounds: the split
// needs the answer BEFORE any exist.
func pantryContentFitH(counter Size) int {
	island := Def(KitchenIsland)
	need := WallThickH + ObstaclePadPx + 2*(island.Visual.H/2+island.Pad) + 1 + counter.H/2 + ObstaclePadPx
	pct := pantryCounterYPct(counter.W)
	return (need*100 + pct - 1) / pct
}

// WaterCoolerRect is the water cooler's sprite box against the pantry's east
// side, clear of the counter; false when the room can't fit it or it gives way
// (clearOf).
func (p PantryRoom) WaterCoolerRect() (Bounds, bool) {
	const (
		// Columns between the cooler's east edge and the room's.
		eastGap = 3
		// Rows from the room's top to just past the cooler's base.
		baseDY = 15
	)
	b := p.Bounds
	if b.H <= 25 || b.W <= 12 {
		return Bounds{}, false
	}
	r, ok := p.offTheCounter(Bounds{b.Right() - eastGap - waterCooler.W, b.Y + baseDY - waterCooler.H, waterCooler.W, waterCooler.H})
	if !ok || !clearOf(r, p.SnackShelfRect) {
		return Bounds{}, false
	}
	return r, true
}

// TrashBinRect is the trash bin's sprite box by the pantry's west edge, clear of
// the counter; false when the room can't fit it or it gives way (clearOf).
func (p PantryRoom) TrashBinRect() (Bounds, bool) {
	b := p.Bounds
	if b.H <= 20 {
		return Bounds{}, false
	}
	r, ok := p.offTheCounter(Bounds{b.X + 3, b.Bottom() - 14, trashBin.W, trashBin.H})
	if !ok || !clearOf(r, p.SnackShelfRect, p.WaterCoolerRect) {
		return Bounds{}, false
	}
	return r, true
}

// clearOf reports whether r overlaps none of others that exist: the pantry's
// small pieces give way, in the order snack shelf, then water cooler, then trash
// bin, each to those before it.
func clearOf(r Bounds, others ...func() (Bounds, bool)) bool {
	for _, other := range others {
		if o, ok := other(); ok && o.Overlaps(r) {
			return false
		}
	}
	return true
}

// snackShelfCenter is the snack shelf's center in a room of bounds b: against
// the WEST wall, since the pantry's only wall-free side is the EAST bridge, which
// must stay open; false for a room too narrow for the shelf plus an east-side
// stander cell, or one with no rows clear of the counter's padded north.
func snackShelfCenter(b Bounds, counter Size) (Point, bool) {
	vis := Def(SnackShelf).Visual
	halfW, halfH := vis.W/2, vis.H/2
	// 1px west margin, the shelf and 3px so the east-side stander has an in-room
	// walkable cell.
	widthFits := b.W >= vis.W+4
	minY := b.Y + WallThickH + ObstaclePadPx + halfH
	maxY := max(pantryCounterNorth(b, counter)-(halfH+1), 0)
	if !widthFits || minY > maxY {
		return Point{}, false
	}
	return Point{b.X + 1 + halfW, clamp(b.Y+Pct(b.H, 30), minY, maxY)}, true
}

// SnackShelfRect is the snack shelf's sprite box; false in a room without one.
func (p PantryRoom) SnackShelfRect() (Bounds, bool) {
	c, ok := snackShelfCenter(p.Bounds, p.CounterSize)
	if !ok {
		return Bounds{}, false
	}
	return centered(c, Def(SnackShelf).Visual), true
}

// placeKitchenIsland places the kitchen island in room pr: refuse-don't-force
// with BOTH-axis clamps, staying clear of the counter's padded north (the
// anti-merge routing constraint). It returns the island body's center, nil when
// the room can't host it, and its four stand slots: E/W beside the body, two S
// at its quarter points.
func placeKitchenIsland(pr Bounds, counter Size) (*Point, []Waypoint) {
	island := Def(KitchenIsland)
	vis := island.Visual
	halfH := vis.H / 2
	const clr = WallThickH + ObstaclePadPx
	// The stands must stay in-room, so the x clamps price the stand extent: the
	// widest east or west seat.
	seats := seatsOf(KitchenIsland)
	standDX := 0
	for _, s := range seats {
		if s.Facing == art.East || s.Facing == art.West {
			standDX = max(standDX, abs(s.DX))
		}
	}
	minX := pr.X + clr + standDX
	maxX := max(pr.Right()-(clr+standDX), 0)
	// The bartenders' approach lane, the walkable row above the body's padded
	// strip, must be in-room too.
	minY := pr.Y + clr + halfH + island.Pad
	maxY := max(pantryCounterNorth(pr, counter)-(halfH+island.Pad+1), 0)
	if minX > maxX || minY > maxY {
		return nil, nil
	}
	at := Point{clamp(pr.X+pr.W/2, minX, maxX), clamp(pr.Y+Pct(pr.H, 40), minY, maxY)}
	// The stands sit ON the island's center row, where the sprites can't overlap
	// each other. A BLOCKED pos is fine for a seat: approachPoint finds the lane
	// BEHIND the island, and the island's south-row sort row occludes the
	// standers' legs.
	stand := seatEntryOf(CatalogName(KitchenIsland))
	var stands []Waypoint
	for _, s := range seats {
		stands = append(stands, Waypoint{Pos: Point{max(at.X+s.DX, 0), at.Y + s.DY}, Facing: s.Facing, Piece: stand})
	}
	return &at, stands
}

// placeSnackShelf is the snack shelf's one slot in room pr; none where it
// doesn't stand.
func placeSnackShelf(pr Bounds, counter Size) []Waypoint {
	pos, ok := snackShelfCenter(pr, counter)
	if !ok {
		return nil
	}
	return []Waypoint{{Pos: pos, Facing: art.West, Piece: catalogEntry(CatalogName(SnackShelf))}}
}
