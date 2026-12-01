package layout

import (
	"slices"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/rng"
)

// Computing an office: the size gate, the floor's zones and the order its pieces
// are placed in.
//
// Compute is the original, procedural office: today's office before the office
// files. With no layout chosen the program lays out the layout office, the
// office files (blueprint.Scene), and nothing it runs calls Compute. It is kept
// as the yardstick: the tests measure the files against it and pin it (the
// golden records under testdata), and the two developer commands read it
// (cmd/layoutgen writes it as a file, cmd/layoutdiff measures the files against
// it). It and the placement code only it reaches (much of this file, most of
// pods.go and decor_place.go, and parts of rooms.go, walls.go, mask.go,
// contract.go, decor.go and placement.go) are not linked into the program,
// nor computed as the package starts. Three tests guard that:
// TestTheProgramLinksNoneOfTodaysOffice (internal/scene) builds cmd/tuios-agent-floor
// and cmd/snap and reads their symbols;
// TestOnlyTheTestsAndToolsNameTodaysOffice (internal/scene) lets only tests,
// layouttest and the two commands name Compute or MinSize outside this package;
// TestNothingInLayoutCallsTodaysOffice lets nothing here call them. Some of this
// file is the program's too: FloorSeed, VariantName and the variant table it
// reads, topMarginOf, doorOf, connectedReach, demoteWalledNorthDesks,
// deskRoutable and unreachableWalkableCells, which Build uses.

// midDividerW is the column between the left rooms and the cubicle band.
const midDividerW = 1

// bandW is the cubicle band's WIDTH in an area innerW wide inside the insets:
// everything east of the left column and its divider. THE formula Compute and
// minLayoutW both step from.
func bandW(innerW, midXPct int) int {
	return max(innerW-(Pct(innerW, midXPct)+midDividerW), 0)
}

// bandH is the band's HEIGHT in the area inner inside the insets of a viewport
// viewportH tall: everything from the top margin to the area's south edge, less
// the appliance aisle. Both its subtractions clamp at 0: the size gate reads it
// on areas too short for a band, where the 0 refuses the office.
func bandH(room *art.Room, inner Bounds, viewportH int) int {
	usable := max(inner.Bottom()-topMarginOf(room, viewportH, inner.Y), 0)
	return max(usable-aisleH(usable), 0)
}

// seatsADesk reports whether the area inner of a viewport viewportH tall seats a
// desk: its band holds the first pod row past the couch's gap, the y-clamp's
// three terms.
func seatsADesk(pack *art.Pack, inner Bounds, viewportH int) bool {
	return bandH(pack.Room(), inner, viewportH) >= deskBandMinH(pack)+couchToDeskExtra(inner.Bottom())
}

// wallPiecesH is the rows the north wall's tallest piece needs above its trim
// row, from the north edge inside the insets: room's clock hangs from the top,
// and the window the door stands in runs down from the window top as tall as
// the door.
func wallPiecesH(room *art.Room) int {
	return max(room.ClockY+room.ClockH, room.WindowTop+room.ElevatorH)
}

// minWallDepth is the top margin's minimum depth below the insets, the apron
// under the wall band included, where the canvas's share would leave too shallow
// a wall to hang room's pieces.
func minWallDepth(room *art.Room) int {
	return wallPiecesH(room) + room.TrimH + room.WallBandToTopMargin
}

// topMarginOf is the top margin, the floor's north edge, in rows from the canvas
// top: room's wall depth, a share of a viewport viewportH tall (a look choice
// approved on the terminal, not derived from the wall's pieces), a top inset
// counting toward it, since the office paints its wall on under the inset;
// never less than minWallDepth below an inset ending at row innerTop.
func topMarginOf(room *art.Room, viewportH, innerTop int) int {
	return max(Pct(viewportH, room.WallDepthPct), min(innerTop+minWallDepth(room), maxCoord))
}

// doorway is the elevator door's top-left and the threshold a character enters at.
type doorway struct{ door, threshold Point }

// doorOf is room's elevator door, in the window wall's last slot, and its
// threshold, where a character enters: room's clearance south of the floor
// line, so a character entering stands on open floor, not on the wall apron
// the straddling wall decor stamps into. The door's bottom row is the band's
// trim row, so it stands on the floor line instead of floating mid-wall. It is
// false for a wall too narrow for the door's slot, which no layout that fits
// has.
func doorOf(room *art.Room, topMargin int, inner Bounds) (doorway, bool) {
	if _, ok := doorSlotX(room, WallSpan(inner)); !ok {
		return doorway{}, false
	}
	door := Point{
		DoorX(room, WallSpan(inner)),
		WallTrimRow(room, WallBandH(room, topMargin)) + 1 - room.ElevatorH,
	}
	return doorway{door, Point{door.X + room.ElevatorW/2, topMargin + room.DoorThresholdClearancePx}}, true
}

// minCubicleAisleH is what the appliance aisle south of the pods never shrinks
// below.
const minCubicleAisleH = 8

func aisleH(usableH int) int {
	const cubicleAislePct = 10
	return max(Pct(usableH, cubicleAislePct), minCubicleAisleH)
}

// couchGapGrowthFloorEnd is the floor's south edge, from the canvas top, past
// which the couch-to-desk gap grows. It once equalled the least layout height by
// coincidence, so it keeps its own name and number.
const couchGapGrowthFloorEnd = 60

// couchToDeskExtra is the couch-to-desk gap's growth for a floor whose south
// edge is floorEnd rows from the canvas top.
func couchToDeskExtra(floorEnd int) int {
	const rowsPerGapRow = 20
	return max(floorEnd-couchGapGrowthFloorEnd, 0) / rowsPerGapRow
}

// widestMidXPct is the widest left column any variant takes: the band gets the
// rest, so this variant prices the width floor for every seed.
func widestMidXPct() int {
	widest := 0
	for _, v := range floorVariants {
		widest = max(widest, v.midXPct())
	}
	return widest
}

// minLayoutW and minLayoutH are the smallest office Compute lays out: an area
// minLayoutW wide inside the insets, and a bare viewport minLayoutH tall. Under
// an inset on the top or bottom the gate asks seatsADesk itself, since the top
// margin is a share of the whole canvas. BOTH axes are SOLVED against the band,
// and the width against the north wall too: no narrower wall holds the first
// window and the door's slot east of it, on the wall the neon sign used to
// stand on. They are solved on each call, a few dozen steps, rather than as
// the package starts, so the program, which never lays out today's office, links
// none of it (TestTheProgramLinksNoneOfTodaysOffice).
func minLayoutW(pack *art.Pack) int {
	room := pack.Room()
	w := max(deskBandMinW(pack), signWallW+room.WindowW+room.WindowEdgeMargin)
	for bandW(w, widestMidXPct()) < deskBandMinW(pack) {
		w++
	}
	return w
}

// signWallW is the wall the neon sign stood on, from the wall's west end inside
// the insets: the panel's offset and width. The office no longer draws the sign,
// but its layout files were drawn on that wall, and the yardstick must not lay
// out an office narrower than they can draw.
const signWallW = 31

func minLayoutH(pack *art.Pack) int {
	h := deskBandMinH(pack)
	for !seatsADesk(pack, Bounds{H: h}, h) {
		h++
	}
	return h
}

// MinSize is the smallest viewport no inset frames that today's office, laid out
// from pack's catalog, lays out on, for a painter that has to TELL the user why
// it draws no office.
func MinSize(pack *art.Pack) Size { return Size{minLayoutW(pack), minLayoutH(pack)} }

// meetingFurnitureMinW is the width a meeting room needs to host the sofa body
// with enough walkable margin for the coarse router to reach the seats buried in
// it. Below it the room degrades to bare floor.
const meetingFurnitureMinW = 30

// roomFitsFurniture reports whether a meeting room's bounds can host its
// sofa/table trio: wide enough for the sofa body and router margin AND tall
// enough for the trio.
func roomFitsFurniture(pack *art.Pack, b Bounds) bool {
	return b.W >= meetingFurnitureMinW && b.H >= trioFitH(pack)
}

// floorVariant is a hand-authored floor geometry. A floor's seed selects one;
// floors past the last repeat the same looks.
type floorVariant int

const (
	// floorStandard is meeting and pantry, a vertical wall between them and the
	// cubicle area, a horizontal wall between meeting and pantry.
	floorStandard floorVariant = iota
	// floorOpenPlan is pantry only, no vertical wall.
	floorOpenPlan
	// floorDense is two meeting rooms, no pantry: each gets a door. It degrades to
	// Standard when too short for two rooms.
	floorDense
	// floorSenior is a larger meeting and pantry (like Standard but a wider left
	// column).
	floorSenior
	// floorLounge is pantry only, no vertical wall (open break area).
	floorLounge
)

// floorVariants is THE roster of variants, which floorVariantOf indexes.
var floorVariants = []floorVariant{floorStandard, floorOpenPlan, floorDense, floorSenior, floorLounge}

// floorVariantOf is the variant a floor of floorSeed takes. The multiplier is
// searched, not derived: it maps floors 0 to 4 to distinct variants.
func floorVariantOf(floorSeed uint64) floorVariant {
	const hashMult = 0x4737819096da1dad
	return floorVariants[floorSeed*hashMult%uint64(len(floorVariants))]
}

// hasMeeting reports whether this variant encloses a meeting room (which is the
// vertical wall's presence).
func (v floorVariant) hasMeeting() bool {
	return v == floorStandard || v == floorDense || v == floorSenior
}

// hasPantryBase is the pantry's presence BEFORE the Dense degrade (Dense has none
// until it degrades on a short terminal).
func (v floorVariant) hasPantryBase() bool {
	return v == floorStandard || v == floorOpenPlan || v == floorSenior || v == floorLounge
}

// midXPct is the left-column split as a percent of the width inside the insets,
// BEFORE the Dense degrade.
func (v floorVariant) midXPct() int {
	switch v {
	case floorOpenPlan:
		return 18
	case floorDense, floorLounge:
		return 22
	case floorSenior:
		return 35
	case floorStandard:
	}
	return 28
}

// floorGeometry is the resolved floor geometry: the variant plus the ONE
// size-dependent bit, hasDualMeeting (a Dense floor tall enough for two meeting
// rooms). A too-short Dense floor gains a pantry and widens to the Standard
// column.
type floorGeometry struct {
	variant        floorVariant
	hasDualMeeting bool
}

func (g floorGeometry) degraded() bool { return g.variant == floorDense && !g.hasDualMeeting }

func (g floorGeometry) hasPantry() bool { return g.degraded() || g.variant.hasPantryBase() }

func (g floorGeometry) midXPct() int {
	if g.degraded() {
		return floorStandard.midXPct()
	}
	return g.variant.midXPct()
}

// floorPlan is the floor's zones, fixed before the free-standing furniture,
// plants and decor are placed in them: the side rooms west of the divider, and
// the cubicle band with its aisle east of it.
type floorPlan struct {
	// pack is the pack whose catalog sizes the floor's pieces.
	pack *art.Pack
	// inner is the area inside the insets, which every zone divides.
	inner     Bounds
	topMargin int
	usableH   int
	// loungeWestClear is the west bound lounge furniture and the whiteboard must
	// clear: the divider wall's east edge, or the band start when no meeting room
	// encloses one.
	loungeWestClear int
	cubicleAisle    Bounds
	podGrid         podGrid
	// pantry is nil on a floor without one.
	pantry            *Bounds
	pantryCounterSize Size
	// meetingRooms is indexed by room id; room 0 is the top room.
	meetingRooms []MeetingRoom
}

// newFloorPlan is the zones the area inner inside the insets of a viewport
// viewportH tall divides into, on a floor of floorSeed's variant.
func newFloorPlan(pack *art.Pack, inner Bounds, viewportH int, floorSeed uint64) *floorPlan {
	topMargin := topMarginOf(pack.Room(), viewportH, inner.Y)
	usableH := inner.Bottom() - topMargin

	variant := floorVariantOf(floorSeed)
	hasMeeting := variant.hasMeeting()
	hasDual := variant == floorDense && usableH >= MinDualMeetingH
	geom := floorGeometry{variant, hasDual}
	hasPantry := geom.hasPantry()
	leftW := Pct(inner.W, geom.midXPct())
	midX := inner.X + leftW

	// Large counter and a routing clearance each side, else the compact fallback.
	const counterSideClearance = 2
	counter := compactCounter(pack)
	if hasPantry && leftW >= PantryCounterLargeW(pack)+2*counterSideClearance {
		counter = largeCounter(pack)
	}

	// CONTENT-FIT: the meeting room donates the surplus below ALL-OR-NOTHING, as a
	// partial donation would cram the trio to its fit gate to buy rows the island
	// still couldn't use.
	halfSplit := usableH / 2
	meetingH := halfSplit
	donated := max(usableH-pantryContentFitH(pack, counter), 0)
	if hasMeeting && !hasDual && donated >= trioFitH(pack) && donated < halfSplit {
		meetingH = donated
	}
	midYSplit := topMargin + meetingH

	// A room too small for its trio still occupies its slot without one, so bounds
	// and furniture can't mis-join. The second room only ever joins a first, so room
	// 0 is always the top one.
	var rooms []MeetingRoom
	addRoom := func(b Bounds) {
		room := MeetingRoom{Bounds: b}
		if roomFitsFurniture(pack, b) {
			trio := placeTrio(pack, b, len(rooms) != 0)
			room.Trio = &trio
		}
		rooms = append(rooms, room)
	}
	if hasMeeting {
		addRoom(Bounds{inner.X, topMargin, leftW, midYSplit - topMargin})
	}
	if hasDual {
		addRoom(Bounds{inner.X, midYSplit, leftW, usableH - usableH/2})
	}
	var pantry *Bounds
	if hasPantry {
		pantry = &Bounds{inner.X, topMargin, leftW, usableH}
		if hasMeeting {
			pantry.Y = midYSplit
			pantry.H = usableH - (midYSplit - topMargin)
		}
	}

	rightX := midX + midDividerW
	rightW := bandW(inner.W, geom.midXPct())
	loungeWestClear := rightX
	if hasMeeting {
		loungeWestClear = midX + WallThickV
	}
	// NOT usableH less the aisle: see bandH for what its clamp buys below the gate.
	cubicleH := bandH(pack.Room(), inner, viewportH)

	podW := PodSide*pack.Room().DeskW + (PodSide-1)*IntraPodGapX
	podH := PodSide*DeskH + (PodSide-1)*IntraPodGapY
	strideX, strideY := podW+InterPodAisleX, podH+InterPodAisleY
	extra := couchToDeskExtra(inner.Bottom())
	return &floorPlan{
		pack:            pack,
		inner:           inner,
		topMargin:       topMargin,
		usableH:         usableH,
		loungeWestClear: loungeWestClear,
		cubicleAisle:    Bounds{rightX, topMargin + cubicleH, rightW, aisleH(usableH)},
		podGrid: podGrid{
			band:             Bounds{rightX, topMargin, rightW, cubicleH},
			cols:             max(max(rightW-InterPodAisleX/2, 0)/strideX, 1),
			rows:             max((max(cubicleH-extra, 0)+InterPodAisleY)/strideY, 1),
			strideX:          strideX,
			strideY:          strideY,
			couchToDeskExtra: extra,
		},
		pantry:            pantry,
		pantryCounterSize: counter,
		meetingRooms:      rooms,
	}
}

// firstMeetingRoom is room 0, the top meeting room; nil on a floor without one.
func (p *floorPlan) firstMeetingRoom() *MeetingRoom {
	if len(p.meetingRooms) == 0 {
		return nil
	}
	return &p.meetingRooms[0]
}

// officeArea is the area inside the viewport's insets an office lays out in;
// false where it is narrower than the smallest office, or seats no desk below the
// top margin, a share of the whole canvas.
func officeArea(pack *art.Pack, v Viewport) (Bounds, bool) {
	inner, ok := v.Inner()
	return inner, ok && inner.W >= minLayoutW(pack) && seatsADesk(pack, inner, v.Size.H)
}

// FloorSeed is a floor's layout seed, from its index: the ONE definition every
// call site shares, so a floor's look and capacity can't drift between paths.
func FloorSeed(floor int) uint64 {
	return uint64(floor) * rng.GoldenGamma //nolint:gosec // a floor's index, from 0
}

// Compute is the office of floor floorSeed on viewport v, laid out inside its
// insets from pack's catalog; false where that area is narrower than the
// smallest office, or seats no desk below the top margin. maxDesks caps the desk
// count: nil fills the office to its physical capacity. The pod grid's geometry
// is always the room's true capacity regardless of the cap.
//
// It panics if the office is still sealed once the #566 guard has dropped every
// decor that can seal it: a layout bug no size is known to reach.
func Compute(pack *art.Pack, v Viewport, maxDesks *int, floorSeed uint64) (*Scene, bool) {
	inner, ok := officeArea(pack, v)
	if !ok {
		return nil, false
	}
	bufW, bufH := v.Size.W, v.Size.H
	plan := newFloorPlan(pack, inner, bufH, floorSeed)

	podDesks := computePodDesks(pack, maxDesks, plan.podGrid)
	deskPoints := make([]Point, len(podDesks))
	for i, d := range podDesks {
		deskPoints[i] = d.At
	}
	var deskArt []Rect
	for _, b := range deskBoxes(pack, deskPoints, inner.Bottom()) {
		deskArt = append(deskArt, asRect(b))
	}
	for _, d := range podDesks {
		if chair, ok := deskChairBox(pack, d, inner); ok {
			deskArt = append(deskArt, asRect(chair))
		}
	}
	podDecor := computePodDecor(pack, plan.podGrid, floorSeed, deskArt)

	// Dense's inter-meeting wall is deliberately solid (#557 door policy).
	roomWalls, doorways := deriveRoomWalls(plan.meetingRooms, plan.pantry)
	reachCanvasEdge(roomWalls, inner, bufH)

	dw, doorFits := doorOf(pack.Room(), plan.topMargin, inner)
	if !doorFits {
		panic("layout: every wall that lays out holds the door's slot")
	}
	door, doorThreshold := dw.door, dw.threshold

	// #566: every lounge piece's padded ground ends west of the threshold column.
	couch := couchPos(pack, plan.podGrid.band, plan.topMargin, plan.loungeWestClear)
	var lounge *Lounge
	var fishTank, floorLamp, sideTable *Point
	if east, blocks := loungeEastGround(pack, couch); !blocks || east <= doorThreshold.X {
		l := placeLounge(pack, couch, door)
		lounge = &l
		fishTank, floorLamp, sideTable = l.FishTank, &l.FloorLamp, &l.SideTable
	}

	waypoints := computeWaypoints(plan, podDecor, lounge, deskPoints)
	candidates := plantCandidates(plan, door, lounge)
	wallDecor := placeWallDecor(plan, door, deskArt, podDecor)

	// The island's 4 slots come BEFORE the shelf's.
	var kitchenIsland *Point
	if plan.pantry != nil {
		var stands []Waypoint
		kitchenIsland, stands = placeKitchenIsland(pack, *plan.pantry, plan.pantryCounterSize)
		waypoints = append(waypoints, stands...)
		waypoints = append(waypoints, placeSnackShelf(pack, *plan.pantry, plan.pantryCounterSize)...)
	}

	// Settle the plants only now, AFTER every waypoint exists.
	singletons := plantObstacleRects(pack, fishTank, floorLamp, sideTable, kitchenIsland, plan.meetingRooms)
	plants := settlePlants(candidates, deskArt, plantClearedStops(waypoints), singletons, plan, floorSeed)

	pieces := wallPieces(pack.Room(), roomWalls, doorways, plan.topMargin)
	buildMask := func(plants []PlantItem, wallDecor []WallDecorItem) *Mask {
		return buildWalkableMask(&maskObstacles{
			pack:            pack,
			bufW:            bufW,
			bufH:            bufH,
			inner:           inner,
			topMargin:       plan.topMargin,
			homeDesks:       deskPoints,
			meetingRooms:    plan.meetingRooms,
			kitchenIsland:   kitchenIsland,
			waypoints:       waypoints,
			plants:          plants,
			floorLamp:       floorLamp,
			loungeSideTable: sideTable,
			fishTank:        fishTank,
			wallDecor:       wallDecor,
			podDecor:        podDecor,
			wallPieces:      pieces,
		})
	}
	// connected is the router's reach of a connected mask; nil while it is severed.
	connected := func(mask *Mask) *ReachSet {
		reach, _ := connectedReach(pack, mask, doorThreshold, deskPoints, inner)
		return reach
	}

	walkable := buildMask(plants, wallDecor)
	// Connectivity guard (#566): a decorative plant may NEVER disconnect the office.
	// The flood runs on EVERY Compute: the check IS the guard, a net for ANY sealing
	// decor.
	reachable := connected(walkable)
	if reachable == nil {
		// The pocket cells sit ACROSS the drain from the seal-causing plant, so target
		// by "settled into the aisle", not "borders the pocket".
		plants = slices.DeleteFunc(plants, func(p PlantItem) bool { return plantGroundInBounds(pack, p, plan.cubicleAisle) })
		walkable = buildMask(plants, wallDecor)
		reachable = connected(walkable)
		// Next rung: only a wall decor that TOUCHES THE FLOOR can seal a lane, so drop
		// those (by footprint, not by kind) before the drastic clear-all-plants.
		if reachable == nil {
			wallDecor = slices.DeleteFunc(wallDecor, func(d WallDecorItem) bool { return d.Kind.StandsOnFloor(pack) })
			walkable = buildMask(plants, wallDecor)
			reachable = connected(walkable)
		}
		if reachable == nil {
			plants = nil
			walkable = buildMask(plants, wallDecor)
			reachable = connected(walkable)
		}
	}
	if reachable == nil {
		panic("layout: #566 connectivity guard: a pocket (or a coarse-unroutable home desk) survived " +
			"dropping every scatter plant AND every floor-standing wall decor; a new NON-decor " +
			"seal cause needs its own fix")
	}

	demoteWalledNorthDesks(pack, podDesks, inner, walkable, reachable)

	corridor := Bounds{inner.X, plan.cubicleAisle.Y, inner.W, plan.cubicleAisle.H}
	s := &Scene{
		pack:          pack,
		BufW:          bufW,
		BufH:          bufH,
		Inner:         inner,
		CubicleBand:   plan.podGrid.band,
		CubicleAisle:  plan.cubicleAisle,
		HomeDesks:     podDesks,
		Waypoints:     waypoints,
		Plants:        plants,
		WallDecor:     wallDecor,
		PodDecor:      podDecor,
		Lounge:        lounge,
		Door:          door,
		DoorThreshold: doorThreshold,
		MeetingRooms:  plan.meetingRooms,
		RoomWalls:     roomWalls,
		Doorways:      doorways,
		WallPieces:    pieces,
		TopMargin:     plan.topMargin,
		Corridor:      corridor,
		Lane:          corridor,
		Walkable:      walkable,
		Reachable:     reachable,
	}
	if plan.pantry != nil {
		s.Pantry = &PantryRoom{Bounds: *plan.pantry, CounterSize: plan.pantryCounterSize, KitchenIsland: kitchenIsland}
	}
	s.WanderZones = wanderZones(s)
	s.Lamps = lamps(s)
	return s, true
}

// plantClearedStops is the stops a scatter plant steps around: every one but
// the pantry counter, large or small. The plants settle blind to the counter,
// and every floor's plants stand where that puts them.
func plantClearedStops(waypoints []Waypoint) []Waypoint {
	return slices.DeleteFunc(slices.Clone(waypoints), func(w Waypoint) bool {
		return w.Piece.Name == CatalogName(Pantry) || w.Piece.Name == pantryCounterSmallEntry
	})
}

// floorSeal is what cuts a floor off from its door: the walkable cells a flood
// from the door's threshold misses, row by row, or else desk, the first desk
// whose South seat has no approach; desk is -1 where none is.
type floorSeal struct {
	cells []Point
	desk  int
}

// connectedReach is the router's reach of mask from the door's threshold where
// the floor is one piece: no walkable cell cut off from the threshold and every
// desk's South seat routable. Otherwise it is nil, with what cuts the floor.
//
// ROUTER granularity, not just the pixel flood's: a 3 px channel is
// pixel-connected and coarse-IMPASSABLE (#566). The seed is the door, where
// agents enter, so it is always in the main component.
func connectedReach(pack *art.Pack, mask *Mask, threshold Point, desks []Point, inner Bounds) (*ReachSet, floorSeal) {
	if cells := unreachableWalkableCells(mask, threshold); len(cells) > 0 {
		return nil, floorSeal{cells: cells, desk: -1}
	}
	reach := ReachFromMask(mask, threshold)
	// South is where demoteWalledNorthDesks retreats, so a reachable south seat
	// proves no decor arrangement strands a desk.
	for i, d := range desks {
		if !deskRoutable(pack, d, art.South, inner, mask, reach) {
			return nil, floorSeal{desk: i}
		}
	}
	return reach, floorSeal{desk: -1}
}

// demoteWalledNorthDesks turns South each North desk whose seat has no
// approach: a narrow band can wall off a back-turned desk's SOUTH front.
// Demote, don't drop.
func demoteWalledNorthDesks(pack *art.Pack, desks []HomeDesk, inner Bounds, mask *Mask, reach *ReachSet) {
	for i, d := range desks {
		if d.Facing == art.North && !deskRoutable(pack, d.At, d.Facing, inner, mask, reach) {
			desks[i].Facing = art.South
		}
	}
}

// deskRoutable reports whether the seat of the desk at desk, facing facing, has
// an approach: approachPoint returns the probed cell itself as its "no side"
// sentinel.
func deskRoutable(pack *art.Pack, desk Point, facing art.Facing, inner Bounds, mask *Mask, reach *ReachSet) bool {
	chair := DeskWalkAnchorFacing(pack, desk, facing, inner)
	return approachPoint(DeskFurnitureDef(pack), chair, facing, mask, chair, reach) != chair
}

// unreachableWalkableCells is the walkable cells NOT reachable from seed by
// 4-connected flood (a sealed pocket), row by row. It is empty when the office is
// one region OR when seed itself is blocked: a bad seed can't judge connectivity,
// so the guard stays a no-op rather than falsely condemning every cell.
func unreachableWalkableCells(mask *Mask, seed Point) []Point {
	if !mask.Walkable(seed.X, seed.Y) {
		return nil
	}
	w, h := mask.Width(), mask.Height()
	open := mask.open.Cells()
	seen := make([]bool, len(open))
	stack := make([]int, 0, w+h)
	visit := func(i int) {
		if open[i] && !seen[i] {
			seen[i] = true
			stack = append(stack, i)
		}
	}
	visit(seed.Y*w + seed.X)
	for len(stack) > 0 {
		i := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		if i >= w {
			visit(i - w)
		}
		if i+w < len(open) {
			visit(i + w)
		}
		if i%w > 0 {
			visit(i - 1)
		}
		if i%w < w-1 {
			visit(i + 1)
		}
	}
	var sealed []Point
	for i, walkable := range open {
		if walkable && !seen[i] {
			sealed = append(sealed, Point{i % w, i / w})
		}
	}
	return sealed
}

// The least corridor aisles the vending machine and printer stand in.
const (
	vendingMinAisleH = 10
	vendingMinAisleW = 30
	printerMinAisleH = 9
	printerMinAisleW = 40
)

// vendingWestGap is the columns from the band's west edge to the vending
// machine's, clear of a vertical wall's foot there.
const vendingWestGap = 3

// corridorCenterY is the center y of a corridor piece h tall: its base one row
// off the aisle's south edge, its art overhanging north.
func corridorCenterY(aisle Bounds, h int) int {
	return CentreYStandingOn(max(aisle.Bottom()-2, 0), h)
}

// clearsTheWorkstations reports whether a corridor appliance centered at pos keeps
// its art off every home desk's workstation: the desk and its filing cabinet, and
// its sitter, since a south-row sitter hangs into the aisle, over the art's top.
// Both facings, since a narrow band demotes a back-turned desk after this runs.
func clearsTheWorkstations(pack *art.Pack, kind FurnitureKind, pos Point, desks []Point, inner Bounds) bool {
	piece := centered(pos, Def(pack, kind).Visual)
	if slices.ContainsFunc(deskBoxes(pack, desks, inner.Bottom()), piece.Overlaps) {
		return false
	}
	for _, desk := range desks {
		for _, facing := range [2]art.Facing{art.North, art.South} {
			foot := DeskWalkAnchorFacing(pack, desk, facing, inner)
			room := pack.Room()
			sitter := Bounds{max(foot.X-room.CharacterSpriteW/2, 0), max(foot.Y-room.WalkingYOff, 0), room.CharacterSpriteW, room.CharacterSpriteH}
			if piece.Overlaps(sitter) {
				return false
			}
		}
	}
	return true
}

// vendingSpot is where the corridor's vending machine stands: slid east from the
// band's west edge, a pod's stride at most, off a workstation standing over it;
// false in an aisle too small for it, so nothing keeps off a machine that isn't
// there.
func vendingSpot(pack *art.Pack, aisle Bounds, west, stride int, desks []Point, inner Bounds) (Point, bool) {
	if aisle.H < vendingMinAisleH || aisle.W <= vendingMinAisleW {
		return Point{}, false
	}
	vis := Def(pack, VendingMachine).Visual
	for dx := 0; dx <= stride; dx++ {
		p := Point{west + vendingWestGap + vis.W/2 + dx, corridorCenterY(aisle, vis.H)}
		if clearsTheWorkstations(pack, VendingMachine, p, desks, inner) {
			return p, true
		}
	}
	return Point{}, false
}

// printerSpot is where the corridor's printer stands: slid west from its corner,
// a pod's stride at most, into the gap between two pods' seats when a south-row
// sitter stands over it, and off the columns of the vending machine, nil where
// there is none; false in an aisle too small for it.
func printerSpot(plan *floorPlan, vending *Point, desks []Point) (Point, bool) {
	pack := plan.pack
	const cornerInset = 10
	aisle := plan.cubicleAisle
	if aisle.H < printerMinAisleH || aisle.W <= printerMinAisleW {
		return Point{}, false
	}
	vis := Def(pack, Printer).Visual
	for dx := 0; dx <= plan.podGrid.strideX; dx++ {
		p := Point{max(plan.podGrid.band.Right()-(cornerInset+dx), 0), corridorCenterY(aisle, vis.H)}
		if !clearsTheWorkstations(pack, Printer, p, desks, plan.inner) {
			continue
		}
		if vending == nil || !centered(p, vis).SharesColumns(centered(*vending, Def(pack, VendingMachine).Visual)) {
			return p, true
		}
	}
	return Point{}, false
}

// computeWaypoints is every waypoint but the pantry's island and snack-shelf
// slots; the meeting rooms' sofa and chair slots are the only ones with a room.
func computeWaypoints(plan *floorPlan, podDecor []PodDecorItem, lounge *Lounge, desks []Point) []Waypoint {
	pack := plan.pack
	var waypoints []Waypoint
	stop := func(pos Point, piece *art.Furniture, facing art.Facing) {
		waypoints = append(waypoints, Waypoint{Pos: pos, Facing: facing, Piece: piece})
	}
	if lounge != nil {
		couchSeat := seatEntryOf(pack, loungeCouchEntry)
		// The couch faces North, its sitters looking at the window.
		for _, seat := range turnedSeats(catalogEntry(pack, loungeCouchEntry).Seats, art.North) {
			stop(Point{max(lounge.CouchCenter.X+seat.DX, 0), lounge.CouchCenter.Y}, couchSeat, seat.Facing)
		}
	}
	if plan.pantry != nil {
		if pos, ok := pantryCounterCenter(pack, *plan.pantry, plan.pantryCounterSize); ok {
			stop(pos, catalogEntry(pack, pantryCounterEntry(pack, plan.pantryCounterSize.W)), art.South)
		}
	}
	// A pod piece whose entry has a dwell is a stop too.
	for _, d := range podDecor {
		if piece := catalogEntry(pack, CatalogName(d.Kind.Kind())); piece.DwellMS != ([2]int{}) {
			stop(d.Pos, piece, art.South)
		}
	}
	var vending *Point
	if pos, ok := vendingSpot(pack, plan.cubicleAisle, plan.podGrid.band.X, plan.podGrid.strideX, desks, plan.inner); ok {
		vending = &pos
		stop(pos, catalogEntry(pack, CatalogName(VendingMachine)), art.South)
	}
	if pos, ok := printerSpot(plan, vending, desks); ok {
		stop(pos, catalogEntry(pack, CatalogName(Printer)), art.South)
	}

	// Group is the room's TRUE index: a trio-less room keeps its slot, so it never
	// shifts.
	sofaSeat, chair := seatEntryOf(pack, CatalogName(MeetingSofaBody)), catalogEntry(pack, CatalogName(MeetingChair))
	for id, room := range plan.meetingRooms {
		if room.Trio == nil {
			continue
		}
		table := room.Trio.Table
		seat := func(x, y int, piece *art.Furniture, facing art.Facing) {
			waypoints = append(waypoints, Waypoint{Pos: Point{max(x, 0), y}, Facing: facing, Piece: piece, Group: id, HasGroup: true})
		}
		for _, sofa := range room.Trio.Sofas {
			facing := art.North
			if sofa.Y < table.Y {
				facing = art.South
			}
			for _, dx := range seatDX(pack) {
				seat(sofa.X+dx, sofa.Y, sofaSeat, facing)
			}
		}
		// The offsets must MIRROR: the table blocks a span symmetric about its center,
		// and an asymmetric pair puts one chair closer to the wood.
		seat(table.X-pack.Room().MeetingChairTableDX, table.Y, chair, art.East)
		seat(table.X+pack.Room().MeetingChairTableDX, table.Y, chair, art.West)
	}
	return waypoints
}

// VariantName is the name of the hand-authored geometry Compute gives floor:
// "standard", "senior", "open-plan", "lounge" or "dense". The table is
// Compute's own (floorVariantOf over FloorSeed): floors 0 to 4 take the five in
// that order, and every other floor one of the five by the same hash, not in
// turn (floor 5 is standard, 6 dense, 7 standard, 8 senior).
func VariantName(floor int) string {
	switch floorVariantOf(FloorSeed(floor)) {
	case floorOpenPlan:
		return "open-plan"
	case floorDense:
		return "dense"
	case floorSenior:
		return "senior"
	case floorLounge:
		return "lounge"
	case floorStandard:
		return "standard"
	}
	return "standard"
}
