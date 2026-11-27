package layout

import (
	"sync"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/rng"
)

// The decor vocabulary: the enums describing every piece of furniture and
// waypoint kind in the office, plus THE table giving each its geometry.

// WaypointKind is a wander destination the Idle state machine can pick; each
// kind controls the pose and sprite an arriving agent takes. Plants and lamps
// are decor, not waypoints.
type WaypointKind int

const (
	// CouchWaypoint is the top-of-cubicle viewing couch facing the city windows.
	CouchWaypoint WaypointKind = iota
	// PantryWaypoint is the pantry counter, kitchen and coffee.
	PantryWaypoint
	// PhoneBoothWaypoint is the aisle phone booth, an agent stands at its door.
	PhoneBoothWaypoint
	// StandingDeskWaypoint is the aisle standing desk, an alternate workstation.
	StandingDeskWaypoint
	// VendingMachineWaypoint is the corridor vending machine.
	VendingMachineWaypoint
	// PrinterWaypoint is the corridor printer.
	PrinterWaypoint
	// MeetingSofaWaypoint is a meeting-room sofa seat, facing the table.
	MeetingSofaWaypoint
	// MeetingChairWaypoint is a meeting-room spot beside the table, facing it.
	MeetingChairWaypoint
	// IslandWaypoint is a kitchen-island spot at the island edge.
	IslandWaypoint
	// SnackShelfWaypoint is the snack shelf, an agent stands browsing it.
	SnackShelfWaypoint
)

// WaypointKinds is every waypoint kind. Order is not load-bearing.
var WaypointKinds = []WaypointKind{
	CouchWaypoint, PantryWaypoint, PhoneBoothWaypoint, StandingDeskWaypoint,
	VendingMachineWaypoint, PrinterWaypoint, MeetingSofaWaypoint, MeetingChairWaypoint,
	IslandWaypoint, SnackShelfWaypoint,
}

// Kind is this waypoint's geometry kind in the unified furniture table; the
// waypoint enum carries only ROLE.
func (k WaypointKind) Kind() FurnitureKind {
	switch k {
	case CouchWaypoint:
		return Couch
	case PantryWaypoint:
		return Pantry
	case PhoneBoothWaypoint:
		return PhoneBooth
	case StandingDeskWaypoint:
		return StandingDesk
	case VendingMachineWaypoint:
		return VendingMachine
	case PrinterWaypoint:
		return Printer
	case MeetingSofaWaypoint:
		return MeetingSofa
	case MeetingChairWaypoint:
		return MeetingChair
	case IslandWaypoint:
		return IslandStand
	case SnackShelfWaypoint:
		return SnackShelf
	}
	panic("layout: unknown waypoint kind")
}

// DwellWindow is a per-spot idle dwell window. RangeMS == 0 is the DECOR
// sentinel (not a wander destination).
type DwellWindow struct {
	// BaseMS is the baseline dwell time at the spot, in milliseconds.
	BaseMS int
	// RangeMS is the extra randomized dwell added on top of BaseMS.
	RangeMS int
}

// DwellDecor is the decor sentinel: scenery, not a wander destination.
var DwellDecor = DwellWindow{}

// PlantFootprint is the plant GROUND footprint shared by the ficus and tall
// plant rows: a shallow POT strip the mask south-anchors to the sprite's base,
// with the leafy canopy overhanging it. Read it through the table.
var PlantFootprint = Size{6, 3}

// ApproachSides is which sides an agent may approach a piece of furniture
// from, in the CANONICAL frame (furniture facing South, toward the viewer).
// Rotated turns it to the live facing, so one stored set works for
// variable-facing furniture.
type ApproachSides struct {
	// N is approachable from the north (-y) in the canonical frame.
	N bool
	// S is approachable from the south (+y, the canonical front).
	S bool
	// E is approachable from the east (+x).
	E bool
	// W is approachable from the west (-x).
	W bool
}

// ApproachAll is approachable from every open side (pantry counter).
var ApproachAll = ApproachSides{true, true, true, true}

// DeskApproach is the home desk's: exclude the south front (the monitor faces
// the viewer; the agent sits behind it), so reachable from N/E/W.
var DeskApproach = ApproachSides{N: true, E: true, W: true}

// seatApproach is the canonical seat approach: front and sides, exclude the
// back. For the couch, seated facing North at the window, that resolves to
// {N, E, W}. A seat walled in on all of those is un-sittable.
var seatApproach = ApproachSides{S: true, E: true, W: true}

// barApproach is the canonical bar-slot approach: behind and sides, never
// across the FRONT, the mirror of seatApproach.
var barApproach = ApproachSides{N: true, E: true, W: true}

// Rotated is this canonical (facing-South) set rotated to the live facing.
func (s ApproachSides) Rotated(facing art.Facing) ApproachSides {
	switch facing {
	case art.North:
		return ApproachSides{N: s.S, S: s.N, E: s.W, W: s.E}
	case art.East:
		return ApproachSides{N: s.E, S: s.W, E: s.S, W: s.N}
	case art.West:
		return ApproachSides{N: s.W, S: s.E, E: s.N, W: s.S}
	case art.South:
	}
	return s
}

// Allows reports whether the absolute unit direction (dx, dy) (north is
// (0,-1), south (0,1), east (1,0), west (-1,0)) is an allowed approach under
// the live facing.
func (s ApproachSides) Allows(facing art.Facing, dx, dy int) bool {
	r := s.Rotated(facing)
	switch {
	case dx == 0 && dy == -1:
		return r.N
	case dx == 0 && dy == 1:
		return r.S
	case dx == 1 && dy == 0:
		return r.E
	case dx == -1 && dy == 0:
		return r.W
	}
	return false
}

// GroundAlign is where a footprint sits inside its VISUAL box on ONE axis.
// Each variant declares INTENT and resolves its offset from visual minus
// footprint, so it can never drift when a sprite is resized.
type GroundAlign uint8

const (
	// GroundStart is flush to the box's LOW edge, north (y) or west (x).
	GroundStart GroundAlign = iota
	// GroundCenter is centered on the sprite center (the placement pos for a
	// PivotCenter pivot).
	GroundCenter
	// GroundEnd is flush to the box's HIGH edge, south (y) or east (x): THE
	// walk-behind shape, a walker parks behind the overhang, occluded by the
	// y-sort.
	GroundEnd
)

// Offset is the pixel offset from the visual box's low edge for a
// footprint-long span inside a visual-long box. Center is
// floor(v/2) - floor(f/2), NOT floor((v-f)/2): the two differ by 1px at
// opposite parity, which lifts the floor lamp's block off its disc. It needs
// footprint <= visual, which the table's invariant test pins for every row.
func (a GroundAlign) Offset(visual, footprint int) int {
	switch a {
	case GroundCenter:
		return visual/2 - footprint/2
	case GroundEnd:
		return visual - footprint
	case GroundStart:
	}
	return 0
}

// FurnitureDef is the definition record for a furniture kind: the single
// source of truth for its ground shape, occupancy semantics and dwell. The
// walkable mask, stand-point, hit-test hitbox and render depth baseline all
// derive from these fields.
type FurnitureDef struct {
	// Pad is the mask pad (px) around the blocked ground, every side.
	Pad int
	// Footprint is the ground footprint the walkable mask stamps (top-down z=0
	// rect), where HasFootprint; slots that add no obstacle of their own, and
	// the runtime-sized pantry counter, have none.
	Footprint Size
	// Visual is the visual sprite size in buffer px, distinct from Footprint
	// (the top-down ground rule): a sprite legitimately overhangs its ground
	// base. Render centering and the z-sort south row derive from this.
	Visual       Size
	HasFootprint bool
	// OccupiesPos means the agent occupies pos DIRECTLY (the sprite renders ON
	// the furniture), so stand-point passes pos through unchanged.
	OccupiesPos bool
	// Exclusive is a single-occupancy DESTINATION: at most one agent is assigned
	// here at a time. A superset of OccupiesPos.
	Exclusive bool
	// Dwell is the per-spot idle dwell window; a zero range marks a kind that is
	// not a wander destination.
	Dwell DwellWindow
	// Approach is the canonical (facing-South) sides an agent may approach from.
	Approach ApproachSides
	// GroundX is where Footprint sits inside the VISUAL box horizontally.
	GroundX GroundAlign
	// GroundY is where Footprint sits inside the VISUAL box vertically.
	GroundY GroundAlign
}

// StandClearance is the first clear pixel beyond a footprint half-extent: one
// past the pad band the mask stamps around the furniture.
func (d FurnitureDef) StandClearance() int { return d.Pad + 1 }

// FurnitureKind is every geometry-bearing furniture or decor KIND, the
// unification axis: the role enums (WaypointKind, PodDecor, PlantKind,
// WallDecor) each map onto these via Kind, so an item's shape is defined
// exactly once.
type FurnitureKind int

const (
	// Couch is the lounge or cubicle-top viewing couch (3 seats).
	Couch FurnitureKind = iota
	// Pantry is the pantry counter (kitchen and coffee).
	Pantry
	// PhoneBooth is an aisle phone booth; its column overhangs north.
	PhoneBooth
	// StandingDesk is an aisle standing desk, an alternate workstation.
	StandingDesk
	// VendingMachine is a corridor vending machine.
	VendingMachine
	// Printer is a corridor floor-standing printer.
	Printer
	// MeetingSofa is a meeting-room sofa SEAT (its body is MeetingSofaBody).
	MeetingSofa
	// MeetingChair is a meeting-room spot beside the table, with no footprint.
	MeetingChair
	// PlantFicus is a potted ficus (6px pot, overhanging canopy).
	PlantFicus
	// PlantTall is a tall potted plant sharing the ficus pot footprint.
	PlantTall
	// PlantFlower is a small flowering plant in a 2px pot.
	PlantFlower
	// PlantSucculent is a low succulent in a 3px pot.
	PlantSucculent
	// Whiteboard is a rolling whiteboard (aisle filler or wall decor).
	Whiteboard
	// Tv is a wall-mounted TV on a wide base.
	Tv
	// Bookshelf is a bookshelf whose base dips into the room.
	Bookshelf
	// BulletinBoard is a cork board, truly wall-hung.
	BulletinBoard
	// ExitSign is an exit sign, wall-hung.
	ExitSign
	// MeetingScreen is a meeting-room presentation screen on a soundbar base.
	MeetingScreen
	// MeetingSofaBody is the meeting-sofa BODY, stamped once per room.
	MeetingSofaBody
	// MeetingTable is the meeting-room table body.
	MeetingTable
	// FloorLamp is the lounge floor lamp.
	FloorLamp
	// LoungeSideTable is the lounge side table.
	LoungeSideTable
	// KitchenIsland is the kitchen-island BODY, stamped once.
	KitchenIsland
	// IslandStand is a standing slot at the kitchen island's edge.
	IslandStand
	// SnackShelf is the snack shelf against the pantry's west wall.
	SnackShelf
	// Desk is the agent's OWNED home workstation.
	Desk
	// FishTank is the aquarium on a low cabinet against the north wall band.
	FishTank
	// DeskChair is a home desk's task chair, seen from behind; decor.
	DeskChair
	// FilingCabinet is the filing cabinet beside a home desk; decor.
	FilingCabinet

	// FurnitureKindCount is the number of kinds.
	FurnitureKindCount
)

// catalogTable is what the catalog says of each kind.
type catalogTable struct {
	defs   [FurnitureKindCount]FurnitureDef
	repels [FurnitureKindCount]bool
}

// table is the furniture catalog by kind, built once from the pack. A
// sync.OnceValue so the package-level initialisers that call Def can run it
// in any order.
var table = sync.OnceValue(func() catalogTable {
	var t catalogTable
	cat := art.BundledFurniture()
	for kind := range FurnitureKindCount {
		f, ok := cat[CatalogName(kind)]
		if !ok {
			panic("layout: the catalog has no entry for " + CatalogName(kind))
		}
		t.defs[kind] = defOf(f)
		t.repels[kind] = f.Has(art.TraitPlantRepel)
	}
	return t
})

// RepelsPlants reports whether a scatter plant must keep clearance from this
// kind when it appears as a NON-waypoint singleton: the plant-obstacle census's
// per-kind authority, the catalog's plant_repel trait.
func RepelsPlants(kind FurnitureKind) bool {
	if kind < 0 || kind >= FurnitureKindCount {
		panic("layout: unknown furniture kind")
	}
	return table().repels[kind]
}

// Def is THE furniture table, one row per kind, read from the pack's
// [furniture.*] catalog: the single source of truth for ground shape, sprite
// size, occupancy, dwell and approach. Never re-type those numbers elsewhere.
func Def(kind FurnitureKind) FurnitureDef {
	if kind < 0 || kind >= FurnitureKindCount {
		panic("layout: unknown furniture kind")
	}
	return table().defs[kind]
}

// DeskFurnitureDef is the home desk descriptor, sugar over the Desk row, kept
// because the desk is per-agent rather than a WaypointKind.
func DeskFurnitureDef() FurnitureDef { return Def(Desk) }

// DeskGroundW is the desk's blocked-GROUND width: the full sprite width (side
// cabinets included), read from the ONE table row so the pod grid's band-edge
// clamps price the honest ground, not the DeskW slot width.
var DeskGroundW = DeskFurnitureDef().Footprint.W

// DeskGroundH is the desk's blocked-GROUND SOUTH edge from its NW corner,
// deliberately NOT the footprint height: GroundEnd anchors the shallow
// DeskFootH strip to the sprite BASE, so its south edge sits the full visual
// height below the corner.
var DeskGroundH = func() int {
	d := DeskFurnitureDef()
	return d.GroundY.Offset(d.Visual.H, d.Footprint.H) + d.Footprint.H
}()

// WalkingYOff is the vertical offset baked into the walking and waypoint
// sprite top-left (p.y - WalkingYOff): the standing sprite height.
const WalkingYOff = 12

// SeatRenderYOff is the vertical offset of the back-view seat sprite top-left
// (pos.y - SeatRenderYOff). The seat's settle cell is
// WalkingYOff - SeatRenderYOff px south of pos.
const SeatRenderYOff = 7

// seatedZOff is how far south of their seat a sitter on seated furniture
// (couch, sofa, meeting chair) sorts.
const seatedZOff = 2

// SeatedSortRow is the depth a sitter on seated furniture at seat sorts at,
// which the furniture under them keys its own depth from.
func SeatedSortRow(seat Point) int { return seat.Y + seatedZOff }

// DeskWalkYOff is the Y offset from a home desk's top-left to the agent's WALK
// anchor: how far south of the desk origin a FAR seat sits.
const DeskWalkYOff = 4

// DeskWalkYOffBack is the same for a NEAR (north-facing) seat.
const DeskWalkYOffBack = WalkingYOff

// Below WalkingYOff the seated sprite's top-left would clamp and land off its
// chair.
const _ = uint(DeskWalkYOffBack - WalkingYOff)

// pointSeed is a point packed into one hash input, its column counted from the
// floor's west edge and its row from the canvas's top. The PACKING is
// load-bearing: every committed still was rendered against it, and swapping
// the halves re-seeds every seat and pot. The reference's u16 p.x-west panics
// below 0; a point is never west of its floor.
func pointSeed(p Point, west int) uint64 {
	return uint64(p.X-west)<<32 | uint64(p.Y) //nolint:gosec // neither is ever below 0
}

// seatNudgePx is half the seeded nudge's span. The chair is CharacterSpriteW on
// a Visual.W desk, so centring leaves 3 px a side and +-2 keeps a pixel of desk
// under each edge.
const seatNudgePx = 2

// seatCenterX is the seat CENTER's x, the ONE value the chair, its occupant and
// the walk that ends there all derive from. It centers on the PAINTED desk,
// whose sprite is wider than DeskW, and carries a per-desk nudge so a pod does
// not read as a stamped grid.
func seatCenterX(desk Point, inner Bounds) int {
	base := desk.X + DeskFurnitureDef().Visual.W/2
	seed := pointSeed(desk, inner.X)
	span := uint64(seatNudgePx*2 + 1)
	nudge := int(rng.SplitMix64(seed)%span) - seatNudgePx
	return max(base+nudge, 0)
}

// DeskWalkAnchorFacing is where an agent walks to and from for its home desk
// (East and West never occur, and take the South arrangement).
func DeskWalkAnchorFacing(desk Point, facing art.Facing, inner Bounds) Point {
	return Point{seatCenterX(desk, inner), DeskSeatRow(desk, facing)}
}

// DeskSeatRow is the row DeskWalkAnchorFacing's seat lies on.
func DeskSeatRow(desk Point, facing art.Facing) int {
	if facing == art.North {
		return desk.Y + DeskWalkYOffBack
	}
	return desk.Y + DeskWalkYOff
}

// SeatedFootCell is the cell where a seated agent's WALK visually ends so the
// seated sprite renders with no arrival jump: the inverse of the render
// top-left under WalkingYOff. It is present for every OccupiesPos furniture and
// absent for obstacles, whose sprite renders AT the approach cell. The Desk
// case takes the South arrangement; a future caller must pass the facing.
func SeatedFootCell(kind FurnitureKind, pos Point, inner Bounds) (Point, bool) {
	if !Def(kind).OccupiesPos {
		return Point{}, false
	}
	switch kind { //nolint:exhaustive // the reference's own match ends in _ => unreachable!
	case Couch, MeetingSofa, MeetingChair:
		return Point{pos.X, pos.Y + (WalkingYOff - SeatRenderYOff)}, true
	case IslandStand:
		return pos, true
	case Desk:
		return DeskWalkAnchorFacing(pos, art.South, inner), true
	}
	panic("layout: furniture sets OccupiesPos but lacks a seated foot cell case")
}

// WallDecor is wall-mounted or wall-leaning furniture, painted as decor in the
// top wall area. Not a wander destination.
type WallDecor int

const (
	// WallBookshelf is a bookshelf against the back wall.
	WallBookshelf WallDecor = iota
	// WallWhiteboard is a wall-mounted whiteboard.
	WallWhiteboard
	// WallBulletinBoard is a cork bulletin board.
	WallBulletinBoard
	// WallExitSign is an exit sign.
	WallExitSign
	// WallMeetingScreen is a wall-mounted meeting-room display.
	WallMeetingScreen
)

// Kind is its geometry kind in the unified furniture table.
func (w WallDecor) Kind() FurnitureKind {
	switch w {
	case WallWhiteboard:
		return Whiteboard
	case WallBookshelf:
		return Bookshelf
	case WallBulletinBoard:
		return BulletinBoard
	case WallExitSign:
		return ExitSign
	case WallMeetingScreen:
		return MeetingScreen
	}
	panic("layout: unknown wall decor")
}

// StandsOnFloor reports whether it stands on the floor rather than hanging on
// the wall: it has a footprint, which the mask stamps and a sealed lane can drop
// it for.
func (w WallDecor) StandsOnFloor() bool { return Def(w.Kind()).HasFootprint }

// Piece is the piece it draws.
func (w WallDecor) Piece() art.Piece {
	switch w {
	case WallBookshelf:
		return art.Bookshelf
	case WallWhiteboard:
		return art.Whiteboard
	case WallBulletinBoard:
		return art.BulletinBoard
	case WallExitSign:
		return art.ExitSign
	case WallMeetingScreen:
		return art.MeetingScreen
	}
	panic("layout: unknown wall decor")
}

// PlantKind is the variety of potted plants; each renders a different sprite.
type PlantKind int

const (
	// PlantKindFicus is a leafy ficus in a 6px pot.
	PlantKindFicus PlantKind = iota
	// PlantKindTall is a tall plant sharing the ficus pot footprint.
	PlantKindTall
	// PlantKindFlower is a small flowering plant (2x2 pot).
	PlantKindFlower
	// PlantKindSucculent is a low succulent (3x2 pot).
	PlantKindSucculent
)

// Kind is its geometry kind in the unified furniture table.
func (p PlantKind) Kind() FurnitureKind {
	switch p {
	case PlantKindFicus:
		return PlantFicus
	case PlantKindTall:
		return PlantTall
	case PlantKindFlower:
		return PlantFlower
	case PlantKindSucculent:
		return PlantSucculent
	}
	panic("layout: unknown plant kind")
}

// Piece is the piece it draws.
func (p PlantKind) Piece() art.Piece {
	switch p {
	case PlantKindFicus:
		return art.Plant
	case PlantKindTall:
		return art.PlantTall
	case PlantKindFlower:
		return art.PlantFlower
	case PlantKindSucculent:
		return art.PlantSucculent
	}
	panic("layout: unknown plant kind")
}

// PodDecor is decor placed in the aisles BETWEEN 2x2 desk pods. Each slot
// draws from a per-floor shuffled bag, so a floor sees every kind before any
// repeats.
type PodDecor int

const (
	// PodPlantTall is a tall plant filling the aisle.
	PodPlantTall PodDecor = iota
	// PodWhiteboard is a rolling whiteboard in the aisle.
	PodWhiteboard
	// PodTv is a wheeled TV cart.
	PodTv
	// PodPhoneBooth is a phone booth.
	PodPhoneBooth
	// PodStandingDesk is a standing desk.
	PodStandingDesk
)

// PodDecors is the randomly-picked pool. Every member's GROUND footprint has to
// fit the aisle width once its row's Pad is added.
var PodDecors = []PodDecor{PodPlantTall, PodWhiteboard, PodTv, PodPhoneBooth, PodStandingDesk}

// Kind is its geometry kind in the unified furniture table. PodPlantTall
// resolves to the SAME row as the free-standing PlantKindTall, and the phone
// booth and standing desk to the same rows as their WaypointKind twins.
func (p PodDecor) Kind() FurnitureKind {
	switch p {
	case PodPlantTall:
		return PlantTall
	case PodWhiteboard:
		return Whiteboard
	case PodTv:
		return Tv
	case PodPhoneBooth:
		return PhoneBooth
	case PodStandingDesk:
		return StandingDesk
	}
	panic("layout: unknown pod decor")
}

// Waypoint is the waypoint this decor also is; false for pure decor.
func (p PodDecor) Waypoint() (WaypointKind, bool) {
	switch p {
	case PodPhoneBooth:
		return PhoneBoothWaypoint, true
	case PodStandingDesk:
		return StandingDeskWaypoint, true
	case PodPlantTall, PodWhiteboard, PodTv:
	}
	return 0, false
}

// Piece is the piece it draws.
func (p PodDecor) Piece() art.Piece {
	switch p {
	case PodPlantTall:
		return art.PlantTall
	case PodWhiteboard:
		return art.Whiteboard
	case PodTv:
		return art.TvStand
	case PodPhoneBooth:
		return art.PhoneBooth
	case PodStandingDesk:
		return art.StandingDesk
	}
	panic("layout: unknown pod decor")
}
