package layout

import (
	"slices"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/rng"
)

// Placing what decorates the office once its zones are fixed: the lounge, the
// wall decor and the scatter plants.

// seatDX is the horizontal seat offsets for a 3-across sofa, relative to the
// middle-seat anchor, shared by the lounge couch and the meeting sofas. Built
// from the catalog's meeting_sofa seats on each call, not as the package starts,
// so the program, which never lays out today's office, links none of it.
func seatDX(pack *art.Pack) [3]int {
	var dx [3]int
	seats := seatsOf(pack, MeetingSofaBody)
	if len(seats) != len(dx) {
		panic("layout: the meeting sofa needs 3 seats")
	}
	for i, s := range seats {
		dx[i] = s.DX
	}
	return dx
}

// fishTankElevatorClearance is the gap kept between the fish tank's east edge
// and the elevator door column, so the spawn threshold never routes around
// furniture.
const fishTankElevatorClearance = 2

func couchPos(pack *art.Pack, band Bounds, topMargin, westClearX int) Point {
	const couchXPct, couchBelowTopMargin = 35, 3
	// westClearX is the divider wall's east edge, which the westmost seat's ground
	// must stay east of, and the side table beyond it.
	seatReach := -seatDX(pack)[0] + Def(pack, Couch).Footprint.W/2
	westReach := max(seatReach, loungeWestReach(pack))
	return Point{
		max(band.X+Pct(band.W, couchXPct), westClearX+westReach),
		topMargin + couchBelowTopMargin,
	}
}

// loungeEastGround is the column past the farthest-east lounge piece's padded
// ground, for a couch at couch; false where no piece blocks any.
func loungeEastGround(pack *art.Pack, couch Point) (int, bool) {
	seat, hasSeat := couchEastGround(pack, couch)
	lamp, hasLamp := loungeFlanksOf(pack, couch.X).eastGround(pack)
	switch {
	case !hasSeat:
		return lamp, hasLamp
	case !hasLamp:
		return seat, true
	}
	return max(seat, lamp), true
}

// couchEastGround is the column past the couch's east seat's padded ground.
func couchEastGround(pack *art.Pack, couch Point) (int, bool) {
	return Def(pack, Couch).eastOfPaddedGround(PivotCenter, Point{couch.X + seatDX(pack)[len(seatDX(pack))-1], couch.Y})
}

// loungeFlankGap is the clear columns between the lounge couch's drawn box and
// each flank.
const loungeFlankGap = 1

// loungeFlanks is the columns the lounge couch's flanks stand on, loungeFlankGap
// off its drawn box: the box is wider than its seats, so a flank inside it
// paints over an arm.
type loungeFlanks struct {
	sideTableX, lampX int
}

func loungeFlanksOf(pack *art.Pack, couchX int) loungeFlanks {
	couchW := Def(pack, MeetingSofaBody).Visual.W
	couchWest := max(couchX-couchW/2, 0)
	sideW := Def(pack, LoungeSideTable).Visual.W
	lampW := Def(pack, FloorLamp).Visual.W
	return loungeFlanks{
		sideTableX: max(couchWest-(loungeFlankGap+sideW-sideW/2), 0),
		lampX:      couchWest + couchW + loungeFlankGap + lampW/2,
	}
}

// loungeWestReach is the columns from the couch's center west to the side
// table's west edge.
func loungeWestReach(pack *art.Pack) int {
	return Def(pack, MeetingSofaBody).Visual.W/2 + loungeFlankGap + Def(pack, LoungeSideTable).Visual.W
}

// west is the side table's west column.
func (f loungeFlanks) west(pack *art.Pack) int {
	return max(f.sideTableX-Def(pack, LoungeSideTable).Visual.W/2, 0)
}

// eastGround is the column past the floor lamp's padded ground, which doesn't
// depend on the lamp's row.
func (f loungeFlanks) eastGround(pack *art.Pack) (int, bool) {
	return Def(pack, FloorLamp).eastOfPaddedGround(PivotCenter, Point{f.lampX, 0})
}

// placeLounge is the lounge vignette around the viewing couch. The lamp sits
// just east so its halo bathes the seating area at night; the side table takes
// the OPPOSITE flank. The aquarium must also stay clear of the elevator door's
// column so the spawn threshold never routes around it.
func placeLounge(pack *art.Pack, couch, door Point) Lounge {
	const (
		// Rows from the couch's center down to the lamp's base: the art grows north
		// from it.
		lampBaseDY = 6
		// One clear floor column of breathing room past the lamp shade's east edge; a
		// center-pinned east edge is (w-1)/2 past the anchor.
		lampTankGap    = 2
		tankAboveCouch = 4
	)
	flanks := loungeFlanksOf(pack, couch.X)
	lampVis := Def(pack, FloorLamp).Visual
	l := Lounge{
		CouchCenter: couch,
		FloorLamp:   Point{flanks.lampX, CentreYStandingOn(couch.Y+lampBaseDY, lampVis.H)},
		SideTable: Point{flanks.sideTableX, CentreYStandingOn(
			SortRowAt(PivotCenter, couch, Def(pack, MeetingSofaBody).Visual.H),
			Def(pack, LoungeSideTable).Visual.H,
		)},
	}
	halfW := Def(pack, FishTank).Visual.W / 2
	cx := l.FloorLamp.X + (lampVis.W-1)/2 + lampTankGap + halfW
	if cx+halfW+fishTankElevatorClearance <= door.X {
		l.FishTank = &Point{cx, max(couch.Y-tankAboveCouch, 0)}
	}
	return l
}

// placeWallDecor places the wall-band decorations, each top-left anchored so its
// bottom row lands on the last wall-band row however tall the band grows; the
// whiteboard stands on the floor instead. The screen hugs room 0's WEST corner
// and the bookshelf spreads EAST, LOAD-BEARING, not taste: the carpet apron
// between the two grounds must drain south AROUND the tucked sofa. Any item
// whose clamped slot would pierce the divider or elevator drops, reopening the
// lane.
func placeWallDecor(plan *floorPlan, door Point, deskArt []Rect, podDecor []PodDecorItem) []WallDecorItem {
	pack := plan.pack
	room := plan.firstMeetingRoom()
	bookshelf := Def(pack, Bookshelf).Visual
	screen := Def(pack, MeetingScreen).Visual
	var decor []WallDecorItem

	// A room narrower than the screen would hang it ACROSS the east wall.
	screenX, hasScreen := 0, false
	if room != nil {
		screenX = room.Bounds.X + 1
		hasScreen = screenX+screen.W < room.Bounds.Right()
	}
	// WEST of the vertical divider too: on narrow trio rooms the drain clamp can
	// push it onto the wall's top segment, where it pierces the glass.
	shelfX := bookshelfX(pack, plan.inner, screen.W, bookshelf.W, screenX, hasScreen, room)
	shelfEastLimit := door.X
	if room != nil {
		shelfEastLimit = min(room.Bounds.Right(), door.X)
	}
	if shelfX+bookshelf.W < shelfEastLimit {
		decor = append(decor, WallDecorItem{WallBookshelf, Point{shelfX, max(plan.topMargin-bookshelf.H, 0)}})
	}
	if pos, ok := ExitSignPos(pack, door, plan.inner.Y); ok {
		decor = append(decor, WallDecorItem{WallExitSign, pos})
	}
	if pos, ok := whiteboardPos(plan, deskArt, podDecor); ok {
		decor = append(decor, WallDecorItem{WallWhiteboard, pos})
	}
	if hasScreen {
		decor = append(decor, WallDecorItem{WallMeetingScreen, Point{screenX, max(plan.topMargin-screen.H, 0)}})
	}
	// A band too short to hang a piece under the neon sign drops it.
	panel := neonPanel(pack.Room(), plan.inner)
	return slices.DeleteFunc(decor, func(d WallDecorItem) bool {
		return panel.Overlaps(boxed(d.Pos, Def(pack, d.Kind.Kind()).Visual))
	})
}

// whiteboardPos is the westmost spot in the aisle east of the divider that hides
// no desk, chair, cabinet or pod decor behind the board; false where there is
// none.
func whiteboardPos(plan *floorPlan, deskArt []Rect, podDecor []PodDecorItem) (Point, bool) {
	pack := plan.pack
	const hintDivisor = 3
	// The hint is not a slot: unsnapped it drops the board on a desk row or in the
	// intra-pod gap, where the wheel strip plugs the pod's own west lane.
	board := Def(pack, Whiteboard)
	hint := Point{plan.loungeWestClear, plan.topMargin + plan.usableH/hintDivisor}
	ground, ok := board.groundRect(PivotTopLeft, hint)
	if !ok {
		return Point{}, false
	}
	groundY, ok := plan.podGrid.snapInterPodGroundY(pack, ground.TL.Y, ground.Size.H)
	if !ok {
		return Point{}, false
	}
	y := max(groundY-(ground.TL.Y-hint.Y), 0)

	var taken []Rect
	// A pod's own whiteboard in the same columns would read as the board's twin.
	var twins []Span
	for _, d := range podDecor {
		box := podDecorBox(pack, d)
		taken = append(taken, asRect(box))
		if d.Kind == PodWhiteboard {
			twins = append(twins, Span{box.X, box.Right()})
		}
	}
	taken = append(taken, deskArt...)
	for x := hint.X; x <= max(plan.podGrid.band.Right()-board.Visual.W, 0); x++ {
		at := Point{x, y}
		east := at.X + board.Visual.W
		if slices.ContainsFunc(twins, func(s Span) bool { return s.End > at.X && east > s.Start }) {
			continue
		}
		if !slices.ContainsFunc(taken, func(r Rect) bool { return rectsOverlap(Rect{at, board.Visual}, r) }) {
			return at, true
		}
	}
	return Point{}, false
}

// bookshelfX is the bookshelf's wall slot: flush east of the meeting screen,
// spread further past the sofa's drain edge, or back to flush when that spread
// would pierce the divider.
func bookshelfX(pack *art.Pack, inner Bounds, screenW, shelfW, screenX int, hasScreen bool, room *MeetingRoom) int {
	const bookshelfXPct = 18
	x := inner.X + Pct(inner.W, bookshelfXPct)
	if !hasScreen {
		return x
	}
	// The ONE flush slot: screen east edge and both grounds' wall-decor pads, so the
	// two pads merge with no strandable apron cell.
	flushEast := screenX + screenW + Def(pack, MeetingScreen).Pad + Def(pack, Bookshelf).Pad
	// The drain term applies only where room 0 HOSTS its trio: with no sofa, pushing
	// the shelf east hangs it over a desk pod's pad, sealing the gap.
	drainEdge, hasSofa := room.sofaEastDrainEdge(pack)
	if !hasSofa {
		return max(x, flushEast)
	}
	// Past the sofa's drain edge by the shelf's own ground pad, then a 2-px walkable
	// channel plus slack.
	drainGap := Def(pack, Bookshelf).Pad + 4
	if spread := max(x, flushEast, drainEdge+drainGap); spread+shelfW < room.Bounds.Right() {
		return spread
	}
	// Back to FLUSH, NOT the percent anchor, which at these widths opens a
	// strandable gap OVER the sofa pad.
	return flushEast
}

// roomyBandMinW is a band wide enough for flanking greenery: the lounge pot's
// west edge, plus breathing room.
const roomyBandMinW = 60

// plantObstacleClearancePx is the air kept between a scatter plant's sprite box
// and any obstacle waypoint's visual box: 1px apart in the same column reads as
// one totem.
const plantObstacleClearancePx = 3

// plantCandidates is the authored plant spots, in settling order. NOT the pantry
// (a plant and its pad block the only bridge to the cubicle area), NOT the
// cubicle top strip (the narrow wall-to-couch gap), NOT a meeting interior's
// middle (seals the door).
func plantCandidates(plan *floorPlan, door Point, lounge *Lounge) []PlantItem {
	pack := plan.pack
	const bandInset = 4
	band := plan.podGrid.band
	flower, succulent := Def(pack, PlantFlower), Def(pack, PlantSucculent)
	plants := []PlantItem{
		// Its pot clear of the divider, which a doorway may cut down to here, and in
		// the corridor beside its appliances: the band's bottom row is a desk row on a
		// packed floor.
		{PlantKindFlower, Point{
			max(band.X+bandInset, plan.loungeWestClear+flower.Visual.W/2),
			corridorCenterY(plan.cubicleAisle, flower.Visual.H),
		}},
		{PlantKindSucculent, Point{
			band.X + max(band.W-bandInset, 0),
			corridorCenterY(plan.cubicleAisle, succulent.Visual.H),
		}},
	}

	// West wall only, clear of the east-wall door and the central sofa/table column;
	// the size gate keeps plant and pad from squeezing the strip below routable
	// width.
	if room := plan.firstMeetingRoom(); room != nil {
		const (
			minPlantedSide   = 30
			westInset        = 5
			tallNorthInset   = 6
			flowerSouthInset = 7
		)
		if b := room.Bounds; b.W >= minPlantedSide && b.H >= minPlantedSide {
			plants = append(plants,
				PlantItem{PlantKindTall, Point{b.X + westInset, b.Y + tallNorthInset}},
				PlantItem{PlantKindFlower, Point{b.X + westInset, b.Y + max(b.H-flowerSouthInset, 0)}},
			)
		}
	}

	// Two ficus spots: a greeting plant west of the elevator and the lounge's west
	// flank. On a narrower band each seals a top-strip pocket.
	if band.W < roomyBandMinW {
		return plants
	}
	const ficusWestOfDoor, ficusBelowTopMargin = 5, 5
	plants = append(plants, PlantItem{PlantKindFicus, Point{max(door.X-ficusWestOfDoor, 0), plan.topMargin + ficusBelowTopMargin}})
	if lounge != nil {
		// A plant's clearance west of the side table, and its ground east of the
		// divider, or no ficus.
		ficus := Def(pack, PlantFicus)
		x := max(loungeFlanksOf(pack, lounge.CouchCenter.X).west(pack)-(plantObstacleClearancePx+ficus.Visual.W-ficus.Visual.W/2), 0)
		if x >= plan.loungeWestClear+ficus.Footprint.W/2 {
			plants = append(plants, PlantItem{PlantKindFicus, Point{x, lounge.CouchCenter.Y}})
		}
	}
	return plants
}

// plantObstacleRects is THE non-waypoint obstacle census a scatter plant must
// clear. EVERY singleton is passed EXPLICITLY (omitting one shipped
// interpenetration bugs) and included only if its kind RepelsPlants; waypoint
// obstacles are firstBlockingWaypoint's job.
func plantObstacleRects(pack *art.Pack, fishTank, floorLamp, sideTable, kitchenIsland *Point, rooms []MeetingRoom) []Rect {
	var rects []Rect
	add := func(kind FurnitureKind, pos *Point) {
		if pos != nil && RepelsPlants(pack, kind) {
			rects = append(rects, asRect(centered(*pos, Def(pack, kind).Visual)))
		}
	}
	add(FishTank, fishTank)
	add(FloorLamp, floorLamp)
	add(LoungeSideTable, sideTable)
	add(KitchenIsland, kitchenIsland)
	for _, room := range rooms {
		if room.Trio != nil {
			add(MeetingSofaBody, &room.Trio.Sofas[0])
			add(MeetingSofaBody, &room.Trio.Sofas[1])
			add(MeetingTable, &room.Trio.Table)
		}
	}
	return rects
}

// settlePlants settles each candidate in turn, one that finds no spot dropped.
// Each must also clear the ones already placed: the corridor's two pots slide
// toward each other.
func settlePlants(
	candidates []PlantItem, deskArt []Rect, waypoints []Waypoint, singletons []Rect, plan *floorPlan, floorSeed uint64,
) []PlantItem {
	pack := plan.pack
	var plants []PlantItem
	for _, p := range candidates {
		obstacles := slices.Clone(singletons)
		for _, q := range plants {
			obstacles = append(obstacles, asRect(centered(q.Pos, Def(pack, q.Kind.Kind()).Visual)))
		}
		if pos, ok := settlePlant(pack, p, deskArt, waypoints, obstacles, plan.podGrid.band, plan.inner, floorSeed); ok {
			plants = append(plants, PlantItem{p.Kind, pos})
		}
	}
	return plants
}

// maxPlantNudgePx clears any single corner appliance without wandering out of
// the authored corner region.
const maxPlantNudgePx = 12

// plantScatterPx is how far into the nudge budget the seeded first try may
// reach: a scattered pot only stands where a displaced one already could.
const plantScatterPx = 4

// The scatter must fit inside the dodge budget.
const _ = uint(maxPlantNudgePx - plantScatterPx)

// settlePlant settles a scatter-plant candidate: it keeps its authored spot (or
// the seeded one beside it) when clear, else slides 1px at a time toward the
// band's horizontal center (bounded) until the desk-art and clearance rules pass.
// SLIDING, not deleting: yield-by-deletion stripped the greenery.
func settlePlant(
	pack *art.Pack, p PlantItem, deskArt []Rect, waypoints []Waypoint, singletons []Rect, band, inner Bounds, floorSeed uint64,
) (Point, bool) {
	dir := -1
	if p.Pos.X < band.X+band.W/2 {
		dir = 1
	}
	clearAt := func(at Point) bool { return plantSpotClear(pack, p.Kind, at, deskArt, waypoints, singletons) }
	slide := func(step int) Point { return Point{max(p.Pos.X+dir*step, 0), p.Pos.Y} }

	seeded := rng.SplitMix64(floorSeed^pointSeed(p.Pos, inner.X)) % (plantScatterPx + 1)
	if first := slide(int(seeded)); clearAt(first) {
		return first, true
	}
	// Beside the blocking obstacle, past its clearance.
	if w, ok := firstBlockingWaypoint(pack, p.Kind, p.Pos, waypoints); ok {
		pv, wv := Def(pack, p.Kind.Kind()).Visual, defOf(w.Piece).Visual
		// From the grown box's EDGES: width-sum arithmetic truncates on odd widths and
		// landed 1px inside the box.
		left := max(w.Pos.X-(wv.W/2+plantObstacleClearancePx), 0)
		right := left + wv.W + 2*plantObstacleClearancePx
		at := Point{right + pv.W/2, p.Pos.Y}
		if dir < 0 {
			at.X = max(left-(pv.W-pv.W/2), 0)
		}
		if clearAt(at) {
			return at, true
		}
	}
	for step := 0; step <= maxPlantNudgePx; step++ {
		if at := slide(step); clearAt(at) {
			return at, true
		}
	}
	return Point{}, false
}

// firstBlockingWaypoint is the first obstacle waypoint whose clearance box the
// plant's spot violates, the thing settlePlant steps around.
func firstBlockingWaypoint(pack *art.Pack, kind PlantKind, pos Point, waypoints []Waypoint) (Waypoint, bool) {
	plant := asRect(centered(pos, Def(pack, kind.Kind()).Visual))
	for _, w := range waypoints {
		def := defOf(w.Piece)
		if def.HasFootprint && OverlapsWithinClearance(plant, asRect(centered(w.Pos, def.Visual)), plantObstacleClearancePx) {
			return w, true
		}
	}
	return Waypoint{}, false
}

// plantSpotClear is both placement rules for one plant spot: the sprite box never
// overlaps a rect in deskArt, and keeps plantObstacleClearancePx of air from
// every singleton and every obstacle waypoint's box.
func plantSpotClear(pack *art.Pack, kind PlantKind, pos Point, deskArt []Rect, waypoints []Waypoint, singletons []Rect) bool {
	plant := asRect(centered(pos, Def(pack, kind.Kind()).Visual))
	if slices.ContainsFunc(deskArt, func(r Rect) bool { return rectsOverlap(plant, r) }) {
		return false
	}
	if slices.ContainsFunc(singletons, func(r Rect) bool { return OverlapsWithinClearance(plant, r, plantObstacleClearancePx) }) {
		return false
	}
	_, blocked := firstBlockingWaypoint(pack, kind, pos, waypoints)
	return !blocked
}

// plantGroundInBounds reports whether scatter plant p's ground rect falls inside
// b (the cubicle aisle): a plant settlePlant relocated onto an obstacle's aisle
// row lands here and can plug the drain, THE seal-causer selector for the #566
// connectivity guard.
func plantGroundInBounds(pack *art.Pack, p PlantItem, b Bounds) bool {
	ground, ok := Def(pack, p.Kind.Kind()).groundRect(PivotCenter, p.Pos)
	return ok && rectsOverlap(ground, asRect(b))
}
