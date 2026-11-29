package layout

import (
	"fmt"
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// The tests of the reference's layout/tests.rs that build an office without
// agents.

// testDefaultDesks is the named default deterministic tests cap at.
const testDefaultDesks = ClassicOfficeDesks

// deskGapY is the desk-grid vertical gap unit (px) the lounge-waypoint bound
// reads; the pod grid itself prices its own spacing.
const deskGapY = 14

func mustCompute(t *testing.T, v Viewport, maxDesks *int, seed uint64) *Scene {
	t.Helper()
	s, ok := Compute(worldtest.Office().Pack, v, maxDesks, seed)
	if !ok {
		t.Fatalf("%+v seed %d: must lay out", v, seed)
	}
	return s
}

// isA reports whether w rests at kind's catalog entry, or, for the pantry, at
// either counter's.
func isA(w Waypoint, kind FurnitureKind) bool {
	if kind == Pantry && w.Piece.Name == pantryCounterSmallEntry {
		return true
	}
	return w.Piece.Name == CatalogName(kind)
}

// waypointsOf is the office's waypoints resting at one of kinds' entries, in
// order.
func waypointsOf(s *Scene, kinds ...FurnitureKind) []Waypoint {
	var out []Waypoint
	for _, w := range s.Waypoints {
		if slices.ContainsFunc(kinds, func(k FurnitureKind) bool { return isA(w, k) }) {
			out = append(out, w)
		}
	}
	return out
}

// The strip under a bottom inset is floor inside the rooms: a room wall that
// runs to the floor's south edge runs on to the canvas's.
func TestARoomWallToTheFloorsSouthEdgeRunsOnUnderTheBottomInset(t *testing.T) {
	v := Viewport{Size: Size{240, 144}, Insets: Insets{Bottom: 12}}
	inner, _ := v.Inner()
	reached := 0
	for seed := range uint64(12) {
		l := mustCompute(t, v, nil, seed)
		for _, seg := range l.RoomWalls {
			if seg.Axis != Vertical {
				continue
			}
			if seg.End == inner.Bottom() {
				t.Errorf("seed %d: %v stops at the floor's south edge", seed, seg)
			}
			if seg.End == l.BufH {
				reached++
			}
		}
	}
	if reached == 0 {
		t.Error("no wall ran to the floor's south edge")
	}
}

// The strip under the west inset is floor inside the rooms too: a room wall
// that runs to the floor's west edge runs on to the canvas's.
func TestARoomWallToTheFloorsWestEdgeRunsOnUnderTheWestInset(t *testing.T) {
	v := Viewport{Size: Size{240, 144}, Insets: Insets{Left: 9, Right: 7}}
	inner, _ := v.Inner()
	reached := 0
	for seed := range uint64(12) {
		l := mustCompute(t, v, nil, seed)
		for _, seg := range l.RoomWalls {
			if seg.Axis != Horizontal {
				continue
			}
			if seg.Start == inner.X {
				t.Errorf("seed %d: %v stops at the floor's west edge", seed, seg)
			}
			if seg.Start == 0 {
				reached++
			}
		}
	}
	if reached == 0 {
		t.Error("no wall ran to the floor's west edge")
	}
}

// Two stacked meeting rooms do NOT interconnect (#557 door policy): their
// shared wall is ONE solid segment, while each room keeps its own centered
// corridor door in the east wall.
func TestDenseInterMeetingWallIsSolidWithACorridorDoorEach(t *testing.T) {
	sawDual := false
	for seed := range uint64(10) {
		l := mustCompute(t, Full(192, 160), new(8), seed)
		if len(l.MeetingRooms) < 2 {
			continue
		}
		sawDual = true
		splitY := l.MeetingRooms[1].Bounds.Y
		var h []WallSegment
		for _, w := range l.RoomWalls {
			if w.Axis == Horizontal && w.Line == splitY {
				h = append(h, w)
			}
		}
		if len(h) != 1 {
			t.Fatalf("seed %d: ONE solid shared wall, got %v", seed, h)
		}
		if h[0].Start != 0 || h[0].End != l.MeetingRooms[1].Bounds.W {
			t.Errorf("seed %d: no inter-meeting door gap, got %v", seed, h[0])
		}
		for id, room := range l.MeetingRooms {
			v := eastWallOf(l, room.Bounds)
			if len(v) != 2 {
				t.Fatalf("seed %d room %d: east wall split by its door, got %v", seed, id, v)
			}
			if v[0].End >= v[1].Start {
				t.Errorf("seed %d room %d: the corridor door gap must be real: %v", seed, id, v)
			}
		}
	}
	if !sawDual {
		t.Error("192x160 seeds 0..10 must reach a dual floor")
	}
}

// eastWallOf is the segments of the wall along b's east edge, north first.
func eastWallOf(l *Scene, b Bounds) []WallSegment {
	var v []WallSegment
	for _, w := range l.RoomWalls {
		if w.Axis == Vertical && w.Line == b.Right() && w.Start >= b.Y && w.End <= b.Bottom() {
			v = append(v, w)
		}
	}
	slices.SortFunc(v, func(a, b WallSegment) int { return a.Start - b.Start })
	return v
}

func TestMeetingRoomsVecIndexesAreTheWaypointRoomIds(t *testing.T) {
	sawDual := false
	for seed := range uint64(10) {
		l := mustCompute(t, Full(192, 160), new(8), seed)
		if _, ok := l.meetingRoomBounds(len(l.MeetingRooms)); ok {
			t.Errorf("seed %d: no room past the last", seed)
		}
		for _, wp := range waypointsOf(l, MeetingSofa, MeetingChair) {
			if !wp.HasGroup {
				t.Fatalf("seed %d: meeting slots carry a room id", seed)
			}
			b, ok := l.meetingRoomBounds(wp.Group)
			if !ok {
				t.Fatalf("seed %d: room id %d has no room", seed, wp.Group)
			}
			if l.MeetingRooms[wp.Group].Trio == nil {
				t.Errorf("seed %d: room %d emits waypoints, so it must host its trio", seed, wp.Group)
			}
			if !b.Contains(wp.Pos) {
				t.Errorf("seed %d: waypoint %v (room %d) outside its room %v", seed, wp.Pos, wp.Group, b)
			}
		}
		if len(l.MeetingRooms) == 2 {
			sawDual = true
			r2 := l.MeetingRooms[1]
			if r2.Trio != nil {
				for _, p := range []Point{r2.Trio.Sofas[0], r2.Trio.Sofas[1], r2.Trio.Table} {
					if !r2.Bounds.Contains(p) {
						t.Errorf("seed %d: room-1 furniture %v must sit inside its own room %v", seed, p, r2.Bounds)
					}
				}
			}
		}
	}
	if !sawDual {
		t.Error("192x160 x seeds 0..10 must reach a dual-meeting Dense floor")
	}
}

func TestDeskIsWalkBehindTheMonitor(t *testing.T) {
	l := mustCompute(t, Full(200, 90), new(64), 0)
	vis := DeskFurnitureDef(worldtest.Office().Pack).Visual
	for _, d := range l.HomeDesks {
		cx := d.At.X + vis.W/2
		if !l.Walkable.Walkable(cx, d.At.Y) {
			t.Errorf("desk %v: north row (monitor overhang) must be walkable (walk-behind)", d)
		}
		south := d.At.Y + vis.H - 1
		if l.Walkable.Walkable(cx, south-Def(worldtest.Office().Pack, Desk).Footprint.H/2) {
			t.Errorf("desk %v: front-contact ground must be blocked", d)
		}
	}
}

// Each size has a 2-desk partial bottom row whose first desk appears at cap-1
// and second at cap, so cap-1 breaks the partial row MID-ROW. A smaller cap
// stops in the earlier full-pod phase instead and never reaches it.
func TestPartialBottomRowCapsMidFillWhenAgentsRunOut(t *testing.T) {
	for _, c := range []struct{ w, h, cap int }{{88, 100, 6}, {88, 125, 8}, {88, 160, 10}} {
		full := mustCompute(t, Full(c.w, c.h), new(testDefaultDesks), 0)
		if len(full.HomeDesks) != c.cap {
			t.Fatalf("%dx%d: expected total desk capacity %d, got %d", c.w, c.h, c.cap, len(full.HomeDesks))
		}
		maxY := 0
		for _, d := range full.HomeDesks {
			maxY = max(maxY, d.At.Y)
		}
		rowAt := func(n int) int {
			count := 0
			for _, d := range mustCompute(t, Full(c.w, c.h), new(n), 0).HomeDesks {
				if d.At.Y == maxY {
					count++
				}
			}
			return count
		}
		for n := 1; n <= c.cap; n++ {
			if got := len(mustCompute(t, Full(c.w, c.h), new(n), 0).HomeDesks); got != n {
				t.Errorf("%dx%d: a cap of %d must truncate to exactly %d desks, got %d", c.w, c.h, n, n, got)
			}
		}
		if got := rowAt(c.cap); got != 2 {
			t.Errorf("%dx%d: partial bottom row seats 2 at cap, got %d", c.w, c.h, got)
		}
		if got := rowAt(c.cap - 1); got != 1 {
			t.Errorf("%dx%d: cap-1 leaves the partial row half-filled, got %d", c.w, c.h, got)
		}
	}
}

func TestEveryRoleEnumVariantMapsToAFurnitureRow(t *testing.T) {
	for _, wd := range []WallDecor{WallBookshelf, WallWhiteboard, WallBulletinBoard, WallExitSign, WallMeetingScreen} {
		if v := Def(worldtest.Office().Pack, wd.Kind()).Visual; v.W <= 0 || v.H <= 0 {
			t.Errorf("wall decor %d must resolve a sized furniture row", wd)
		}
	}
	for _, pk := range []PlantKind{PlantKindFicus, PlantKindTall, PlantKindFlower, PlantKindSucculent} {
		def := Def(worldtest.Office().Pack, pk.Kind())
		if !def.HasFootprint {
			t.Errorf("plant %d must have a ground footprint", pk)
		}
		if def.Visual.W <= 0 || def.Visual.H <= 0 {
			t.Errorf("plant %d must have a sized visual", pk)
		}
	}
}

// 4000x4000 px: the percentage math's h*30 = 120,000 is well past 16 bits.
func TestComputeDoesNotOverflowOnHugeTerminal(t *testing.T) {
	t.Parallel()
	for _, variant := range floorVariants {
		t.Run(fmt.Sprint(variant), func(t *testing.T) {
			t.Parallel()
			seed := uint64(0)
			for floorVariantOf(seed) != variant {
				seed++
			}
			if _, ok := Compute(worldtest.Office().Pack, Full(4000, 4000), new(testDefaultDesks), seed); !ok {
				t.Errorf("huge terminal (variant %d) must lay out, not overflow", variant)
			}
		})
	}
}

func TestNoneFillsDesksPastTheOldCapOnALargeBuffer(t *testing.T) {
	l := mustCompute(t, Full(800, 500), nil, 0)
	if len(l.HomeDesks) <= testDefaultDesks {
		t.Errorf("no cap must fill past the old %d-desk cap, got %d", testDefaultDesks, len(l.HomeDesks))
	}
}

func TestComputeReturnsNoneAtExactBoundary(t *testing.T) {
	pack := worldtest.Office().Pack
	if _, ok := Compute(pack, Full(minLayoutW(pack)-1, minLayoutH(pack)), new(1), 0); ok {
		t.Error("one pixel below the least width must not lay out")
	}
	if _, ok := Compute(pack, Full(minLayoutW(pack), minLayoutH(pack)-1), new(1), 0); ok {
		t.Error("one pixel below the least height must not lay out")
	}
	if _, ok := Compute(pack, Full(minLayoutW(pack), minLayoutH(pack)), new(1), 0); !ok {
		t.Error("exactly at the boundary must lay out")
	}
}

// The bare minimum lays out, and a one-unit inset on any edge of it refuses the
// office: a side one narrows the area inside it under the minimum width, and a
// top or a bottom one shortens the band, the top margin being a share of the
// whole canvas.
func TestAnInsetOnAnyEdgeRefusesTheBareMinimum(t *testing.T) {
	size := Size{minLayoutW(worldtest.Office().Pack), minLayoutH(worldtest.Office().Pack)}
	if _, ok := Compute(worldtest.Office().Pack, Viewport{Size: size}, new(1), 0); !ok {
		t.Error("the bare minimum lays out")
	}
	for _, insets := range []Insets{{Top: 1}, {Right: 1}, {Bottom: 1}, {Left: 1}} {
		if _, ok := Compute(worldtest.Office().Pack, Viewport{Size: size, Insets: insets}, new(1), 0); ok {
			t.Errorf("%+v must refuse the office", insets)
		}
	}
}

// Insets that meet or cross leave no area inside them.
func TestInsetsThatMeetLeaveNoInnerArea(t *testing.T) {
	inner := func(in Insets) (Bounds, bool) {
		return Viewport{Size: Size{10, 8}, Insets: in}.Inner()
	}
	if got, ok := inner(Insets{Left: 4, Right: 5}); !ok || got != (Bounds{4, 0, 1, 8}) {
		t.Errorf("got %v %v", got, ok)
	}
	for _, in := range []Insets{{Left: 4, Right: 6}, {Left: 11}, {Top: 3, Bottom: 5}} {
		if got, ok := inner(in); ok {
			t.Errorf("%+v: got %v", in, got)
		}
	}
}

// The advertised minimum is a promise the painter repeats to the user, so it
// has to be a size an agent can actually SIT at.
func TestEveryFloorVariantSeatsADeskAtTheMinimumLayoutSize(t *testing.T) {
	narrowest, shortest := u16Max, u16Max
	for seed := range uint64(64) {
		l := mustCompute(t, Full(minLayoutW(worldtest.Office().Pack), minLayoutH(worldtest.Office().Pack)), nil, seed)
		if len(l.HomeDesks) == 0 {
			t.Errorf("seed %d: the minimum lays out an office with no desk to seat anyone", seed)
		}
		narrowest = min(narrowest, l.CubicleBand.W)
		shortest = min(shortest, l.CubicleBand.H)
	}
	if narrowest < deskBandMinW(worldtest.Office().Pack) {
		t.Errorf("the width floor leaves a band narrower (%d) than one desk needs (%d)", narrowest, deskBandMinW(worldtest.Office().Pack))
	}
	if shortest != deskBandMinH(worldtest.Office().Pack) {
		t.Errorf("the height floor overshoots: the band is taller (%d) than one desk needs (%d)", shortest, deskBandMinH(worldtest.Office().Pack))
	}
}

func TestComputeZonesAreOrderedTopToBottomAndNonoverlapping(t *testing.T) {
	l := mustCompute(t, Full(120, 80), new(6), 0)
	if l.CubicleBand.Y >= l.CubicleAisle.Y {
		t.Errorf("band %v, aisle %v", l.CubicleBand, l.CubicleAisle)
	}
	if l.CubicleBand.Bottom() > l.CubicleAisle.Y {
		t.Error("cubicle overlaps cubicle aisle")
	}
	if l.CubicleAisle.Bottom() > l.BufH {
		t.Error("cubicle aisle leaves the buffer")
	}
}

// Narrow buffers force one pod column even when the 36px pod doesn't fit, so
// the pod's 2nd desk column is the one that can land past the band's right
// edge, or entirely off-buffer.
func TestNarrowWidthDesksStayInsideTheBandWithAnchorsOnBuffer(t *testing.T) {
	for _, w := range []int{40, 50, 60} {
		for seed := range uint64(6) {
			l, ok := Compute(worldtest.Office().Pack, Full(w, 70), new(8), seed)
			if !ok {
				continue
			}
			for _, d := range l.HomeDesks {
				if d.At.X < l.CubicleBand.X {
					t.Errorf("%dx70 seed %d: desk x=%d west of band x=%d", w, seed, d.At.X, l.CubicleBand.X)
				}
				if d.At.X+DeskW > l.CubicleBand.Right() {
					t.Errorf("%dx70 seed %d: desk x=%d overflows the band's right edge %d", w, seed, d.At.X, l.CubicleBand.Right())
				}
				a := DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, art.South, l.Inner)
				if a.X >= l.BufW || a.Y >= l.BufH {
					t.Errorf("%dx70 seed %d: walk anchor %v is off-buffer (%dx%d)", w, seed, a, l.BufW, l.BufH)
				}
			}
		}
	}
}

func TestComputePlacesAllWaypointKinds(t *testing.T) {
	l := mustCompute(t, Full(120, 96), new(1), 0)
	// Only the couch and the pantry are unconditional; the rest ride a random pod
	// decor pick.
	if len(l.Waypoints) < 2 {
		t.Errorf("%d waypoints", len(l.Waypoints))
	}
	if len(waypointsOf(l, Couch)) == 0 || len(waypointsOf(l, Pantry)) == 0 {
		t.Error("the couch and the pantry are unconditional")
	}
	for _, w := range l.Waypoints {
		expectInItsArea(t, l, w)
	}
}

// expectInItsArea checks that w lies in the area its piece is placed in.
func expectInItsArea(t *testing.T, l *Scene, w Waypoint) {
	t.Helper()
	switch {
	case isA(w, Pantry), isA(w, IslandStand), isA(w, SnackShelf):
		if l.Pantry == nil || !l.Pantry.Bounds.Contains(w.Pos) {
			t.Errorf("%+v outside the pantry", w)
		}
	case isA(w, Couch):
		if w.Pos.Y < l.TopMargin || w.Pos.Y >= l.CubicleBand.Y+deskGapY {
			t.Errorf("couch at %v", w.Pos)
		}
	case isA(w, PhoneBooth), isA(w, StandingDesk), isA(w, VendingMachine), isA(w, Printer):
		if w.Pos.Y < l.TopMargin {
			t.Errorf("%+v above the top margin %d", w, l.TopMargin)
		}
	case isA(w, MeetingSofa), isA(w, MeetingChair):
		if len(l.MeetingRooms) == 0 || !w.HasGroup {
			t.Errorf("%+v", w)
		}
	default:
		t.Errorf("%+v rests at no stop of today's office", w)
	}
}

// A pod's back row faces the front row across the thin intra-pod gap, whose
// edge cell sits in a coarse cell straddling the desk that the reach set
// rejects: only the deeper reachable-aware scan finds it, and only a far-side
// probe prefers it.
func TestEveryHomeDeskHasAReachableApproachOnItsOwnFarSide(t *testing.T) {
	for _, size := range []Size{{192, 158}, {160, 120}, {240, 160}} {
		l := mustCompute(t, Full(size.W, size.H), new(64), 0)
		// Without this the loop is vacuous: chair, probe and assertion agree under
		// any single facing.
		if !slices.ContainsFunc(l.HomeDesks, func(d HomeDesk) bool { return d.Facing == art.North }) {
			t.Errorf("%v: no desk faces north, the pod back row never turned around", size)
		}
		for _, d := range l.HomeDesks {
			chair := DeskWalkAnchorFacing(worldtest.Office().Pack, d.At, d.Facing, l.Inner)
			const probeDist = 40
			origin := Point{chair.X, max(chair.Y-probeDist, 0)}
			if d.Facing == art.North {
				origin.Y = chair.Y + probeDist
			}
			a := approachPoint(DeskFurnitureDef(worldtest.Office().Pack), chair, d.Facing, l.Walkable, origin, l.Reachable)
			if a == chair {
				t.Errorf("%v desk %v: no reachable approach", size, d)
			}
			// The contract is the ROTATED approach set: an E/W cell at the chair's row
			// is legitimate.
			if d.Facing == art.North {
				if a.Y < chair.Y {
					t.Errorf("%v desk %v faces north: approach %v is NORTH of %v, the side its occupant sits on", size, d, a, chair)
				}
			} else if a.Y > chair.Y {
				t.Errorf("%v desk %v faces south: approach %v is SOUTH of %v, the side its occupant sits on", size, d, a, chair)
			}
			if !l.Reachable.Reaches(a) {
				t.Errorf("%v desk %v: approach %v must be routable", size, d, a)
			}
		}
	}
}

// 120 wide so the meeting room clears meetingFurnitureMinW: a 96-wide office's
// is too narrow to route to the sofa seats and is intentionally left bare.
func TestSofasSeatThreePeople(t *testing.T) {
	l := mustCompute(t, Full(120, 80), new(4), 0)
	couch := waypointsOf(l, Couch)
	if len(couch) != 3 {
		t.Fatalf("lounge couch should seat 3, got %d", len(couch))
	}
	xs := make([]int, 0, len(couch))
	for _, w := range couch {
		if w.HasGroup {
			t.Error("couch keeps no room id (grouping is at the chitchat layer)")
		}
		xs = append(xs, w.Pos.X)
	}
	slices.Sort(xs)
	if xs[1]-xs[0] != 6 || xs[2]-xs[1] != 6 {
		t.Errorf("couch seats are 6px apart: %v", xs)
	}
	if l.Lounge == nil || l.Lounge.CouchCenter.X != xs[1] {
		t.Errorf("sprite center sits on the middle seat: %+v", l.Lounge)
	}
	if len(l.MeetingRooms) == 0 {
		t.Fatal("expected a meeting room")
	}
	sofas := 0
	for _, r := range l.MeetingRooms {
		if r.Trio != nil {
			sofas += len(r.Trio.Sofas)
		}
	}
	if got := len(waypointsOf(l, MeetingSofa)); got != 3*sofas {
		t.Errorf("each meeting sofa seats 3: %d seats on %d sofas", got, sofas)
	}
}

func TestMeetingSlotsTrackMeetingTrios(t *testing.T) {
	var sawRoom, sawNoRoom, sawDual bool
	for seed := range uint64(40) {
		l := mustCompute(t, Full(160, 120), new(8), seed)
		slots := waypointsOf(l, MeetingSofa, MeetingChair)
		rooms := len(l.MeetingRooms)
		if rooms == 0 {
			sawNoRoom = true
			if len(slots) != 0 {
				t.Errorf("seed %d: no meeting room but %d meeting slots", seed, len(slots))
			}
			continue
		}
		sawRoom = true
		if len(waypointsOf(l, MeetingSofa)) == 0 {
			t.Errorf("seed %d: meeting room but no sofa slot", seed)
		}
		if len(waypointsOf(l, MeetingChair)) == 0 {
			t.Errorf("seed %d: meeting room but no chair seat", seed)
		}
		inRoom1 := false
		for _, w := range slots {
			if !w.HasGroup || w.Group >= rooms {
				t.Errorf("seed %d: room id %d (%v) out of range %d", seed, w.Group, w.HasGroup, rooms)
			}
			inRoom1 = inRoom1 || w.Group == 1
		}
		if rooms == 2 {
			sawDual = true
			if !inRoom1 {
				t.Errorf("seed %d: dual meeting but no room-1 slot", seed)
			}
		}
	}
	if !sawRoom || !sawNoRoom || !sawDual {
		t.Errorf("seeds must reach a room (%v), no room (%v) and two rooms (%v)", sawRoom, sawNoRoom, sawDual)
	}
}

// The two sofas face each other across the table, so the table must sit
// vertically EQUIDISTANT from both, a relative invariant swept across sizes and
// seeds since the positions are window-height-driven.
func TestMeetingTableIsCenteredBetweenItsTwoSofas(t *testing.T) {
	for _, size := range []Size{{128, 80}, {160, 120}, {192, 160}, {240, 160}} {
		for seed := range uint64(8) {
			l, ok := Compute(worldtest.Office().Pack, Full(size.W, size.H), new(8), seed)
			if !ok {
				continue
			}
			for id, room := range l.MeetingRooms {
				if room.Trio == nil {
					continue
				}
				gapN := abs(room.Trio.Table.Y - room.Trio.Sofas[0].Y)
				gapS := abs(room.Trio.Sofas[1].Y - room.Trio.Table.Y)
				if abs(gapN-gapS) > 1 {
					t.Errorf("%v seed %d room %d: table not centered between sofas (north gap %dpx, south gap %dpx)", size, seed, id, gapN, gapS)
				}
			}
		}
	}
}

func TestMeetingSlotsFaceTheTable(t *testing.T) {
	for seed := range uint64(40) {
		l := mustCompute(t, Full(160, 120), new(8), seed)
		for _, w := range l.Waypoints {
			if !w.HasGroup {
				continue
			}
			trio := l.MeetingRooms[w.Group].Trio
			if trio == nil {
				t.Fatalf("seed %d: slot's room hosts a trio", seed)
			}
			if isA(w, MeetingSofa) {
				want := art.North
				if w.Pos.Y < trio.Table.Y {
					want = art.South
				}
				if w.Facing != want {
					t.Errorf("seed %d: sofa %v vs table %v faces %d, want %d", seed, w.Pos, trio.Table, w.Facing, want)
				}
			}
			if isA(w, MeetingChair) {
				want := art.West
				if w.Pos.X < trio.Table.X {
					want = art.East
				}
				if w.Facing != want {
					t.Errorf("seed %d: chair %v vs table %v faces %d, want %d", seed, w.Pos, trio.Table, w.Facing, want)
				}
			}
		}
	}
}

// DELIBERATELY walkable, unlike the island's in-body slots: the chair has no
// furniture body to sit inside, so blocking the cell would ripple the mask and
// approach for a piece a walker can visually clip at worst.
func TestMeetingChairCellsStayWalkable(t *testing.T) {
	for seed := range uint64(40) {
		for _, size := range []Size{{160, 120}, {200, 100}, {240, 140}} {
			l := mustCompute(t, Full(size.W, size.H), new(8), seed)
			for _, wp := range waypointsOf(l, MeetingChair) {
				if !l.Walkable.Walkable(wp.Pos.X, wp.Pos.Y) {
					t.Errorf("seed %d @ %v: meeting chair %v is non-walkable", seed, size, wp.Pos)
				}
			}
		}
	}
}

// wallDecorOf is the first wall decor of kind.
func wallDecorOf(s *Scene, kind WallDecor) (Point, bool) {
	for _, d := range s.WallDecor {
		if d.Kind == kind {
			return d.Pos, true
		}
	}
	return Point{}, false
}

func TestComputePlacesBookshelfOnWallAndWhiteboardInWalkway(t *testing.T) {
	l := mustCompute(t, Full(120, 96), new(1), 0)
	bookshelf, ok := wallDecorOf(l, WallBookshelf)
	if !ok || bookshelf.Y >= l.CubicleBand.Y {
		t.Errorf("bookshelf %v %v", bookshelf, ok)
	}
	whiteboard, ok := wallDecorOf(l, WallWhiteboard)
	if !ok || whiteboard.Y <= l.CubicleBand.Y {
		t.Errorf("whiteboard %v %v", whiteboard, ok)
	}
}

func TestWhiteboardBlocksOnlyItsWheelBaseNotTheElevatedPanel(t *testing.T) {
	l := mustCompute(t, Full(120, 96), new(1), 0)
	pos, ok := wallDecorOf(l, WallWhiteboard)
	if !ok {
		t.Fatal("a free-standing whiteboard")
	}
	// Top-left anchored: the 14x11 sprite's wheels sit at rows 8-10.
	if !l.Walkable.Walkable(pos.X+5, pos.Y+2) {
		t.Error("the elevated whiteboard panel must NOT block the floor")
	}
	if l.Walkable.Walkable(pos.X+5, pos.Y+9) {
		t.Error("the whiteboard wheel base must block the floor")
	}
}

func TestFishTankSitsEastOfTheLoungeLampClearOfTheElevator(t *testing.T) {
	l := mustCompute(t, Full(192, 160), new(testDefaultDesks), 0)
	if l.Lounge == nil || l.Lounge.FishTank == nil {
		t.Fatal("lounge and tank fit at this size")
	}
	tank := *l.Lounge.FishTank
	halfW := Def(worldtest.Office().Pack, FishTank).Visual.W / 2
	lampEast := l.Lounge.FloorLamp.X + (Def(worldtest.Office().Pack, FloorLamp).Visual.W-1)/2
	if tank.X-halfW != lampEast+2 {
		t.Errorf("tank west edge %d sits exactly the pinned gap past the lamp's east edge %d", tank.X-halfW, lampEast)
	}
	if tank.X+halfW+fishTankElevatorClearance > l.Door.X {
		t.Error("tank + clearance stays west of the elevator door column")
	}
	// The reference also asserts, at five more sizes, that a tank requires the
	// lounge: a tank lives in a Lounge here, so the type holds it.
}

func TestMeetingTableEndsAreChairSeatsNotStands(t *testing.T) {
	l := mustCompute(t, Full(192, 160), new(testDefaultDesks), 0)
	trio := l.MeetingRooms[0].Trio
	if trio == nil {
		t.Fatal("trio")
	}
	chairs := waypointsOf(l, MeetingChair)
	if len(chairs) != 2 {
		t.Fatalf("one chair per table end, got %d", len(chairs))
	}
	west, east := chairs[0], chairs[1]
	if west.Pos.X > east.Pos.X {
		west, east = east, west
	}
	if west.Pos.X >= trio.Table.X || east.Pos.X <= trio.Table.X {
		t.Fatalf("a chair each side of the table: %v %v", west.Pos, east.Pos)
	}
	if west.Facing != art.East || east.Facing != art.West {
		t.Error("both chairs face the table")
	}
	if west.Pos.Y != trio.Table.Y {
		t.Error("chairs sit on the table's row")
	}
	if trio.Table.X-west.Pos.X != east.Pos.X-trio.Table.X {
		t.Error("chair offsets mirror around the table center")
	}
}

// A phantom trailing aisle below the last pod row once starved the residual
// height, so a bottom row that physically fits never fired (#552).
func TestPodGridFillsEveryDeskRowThatFits(t *testing.T) {
	for _, w := range []int{140, 160, 192, 215, 240} {
		for h := 100; h <= 240; h += 10 {
			l, ok := Compute(worldtest.Office().Pack, Full(w, h), new(64), 0)
			if !ok || len(l.HomeDesks) == 0 {
				continue
			}
			lowest := 0
			for _, d := range l.HomeDesks {
				lowest = max(lowest, d.At.Y)
			}
			nextRowY := lowest + DeskH + InterPodAisleY
			deskYMax := l.CubicleBand.Bottom() - DeskGroundH(worldtest.Office().Pack)
			if nextRowY <= deskYMax {
				t.Errorf("%dx%d: a whole desk row fits below the grid (%d <= %d)", w, h, nextRowY, deskYMax)
			}
		}
	}
}

// Widening only ADDS columns (band-relative offsets never move), so a resize
// can't make inter-desk spacing jump (#553).
func TestDeskColumnsStayOnOneLatticeAndNeverShiftWithWidth(t *testing.T) {
	strideX := PodSide*DeskW + (PodSide-1)*IntraPodGapX + InterPodAisleX
	var prev []int
	for w := 140; w <= 260; w += 4 {
		l, ok := Compute(worldtest.Office().Pack, Full(w, 160), new(64), 0)
		if !ok {
			continue
		}
		origin := l.CubicleBand.X + InterPodAisleX/2
		var offs []int
		for _, d := range l.HomeDesks {
			offs = append(offs, d.At.X-origin)
		}
		slices.Sort(offs)
		offs = slices.Compact(offs)
		for _, off := range offs {
			if inPod := off % strideX; inPod != 0 && inPod != DeskW+IntraPodGapX {
				t.Errorf("%dx160: column offset %d is off the pod lattice (in pod %d)", w, off, inPod)
			}
		}
		for _, off := range prev {
			if !slices.Contains(offs, off) {
				t.Errorf("%dx160: existing columns moved or vanished on widen: %v -> %v", w, prev, offs)
				break
			}
		}
		prev = offs
	}
}

func TestDeskRowsStayOnOneLattice(t *testing.T) {
	strideY := PodSide*DeskH + (PodSide-1)*IntraPodGapY + InterPodAisleY
	for _, w := range []int{140, 160, 192, 240} {
		for h := 100; h <= 240; h += 20 {
			l, ok := Compute(worldtest.Office().Pack, Full(w, h), new(64), 0)
			if !ok || len(l.HomeDesks) == 0 {
				continue
			}
			originY := l.HomeDesks[0].At.Y
			for _, d := range l.HomeDesks {
				off := d.At.Y - originY
				if inPod := off % strideY; inPod != 0 && inPod != DeskH+IntraPodGapY {
					t.Errorf("%dx%d: desk row offset %d is off the row lattice (in pod %d)", w, h, off, inPod)
				}
			}
		}
	}
}

func TestFicusGreetsAtTheElevatorAndFillsTheLoungeWestFlank(t *testing.T) {
	l := mustCompute(t, Full(192, 160), new(testDefaultDesks), 0)
	var ficus []Point
	for _, p := range l.Plants {
		if p.Kind == PlantKindFicus {
			ficus = append(ficus, p.Pos)
		}
	}
	if len(ficus) != 2 {
		t.Fatalf("both ratified ficus spots place at 192x160, got %v", ficus)
	}
	if !slices.ContainsFunc(ficus, func(p Point) bool { return p.X+12 > l.Door.X && p.Y < l.CubicleBand.Y+12 }) {
		t.Errorf("one ficus greets beside the elevator: %v", ficus)
	}
	if l.Lounge == nil {
		t.Fatal("lounge")
	}
	if !slices.ContainsFunc(ficus, func(p Point) bool { return p.X < l.Lounge.CouchCenter.X }) {
		t.Errorf("one ficus fills the lounge west flank: %v", ficus)
	}
}

// Each standing fixture's height in percent of a figure's, within its band.
func TestStandingFixturesAreInProportionToAFigure(t *testing.T) {
	for _, c := range []struct {
		name           string
		h              int
		minPct, maxPct int
	}{
		// Person-height: a figure reaches the brand panel.
		{"vending machine", Def(worldtest.Office().Pack, VendingMachine).Visual.H, 100, 115},
		// A floor-standing copier: its lid at a figure's waist.
		{"printer", Def(worldtest.Office().Pack, Printer).Visual.H, 60, 75},
		// Its taps at a standing figure's hand.
		{"water cooler", waterCooler(worldtest.Office().Pack).H, 70, 80},
		// Coats hang at a figure's shoulders.
		{"coat rack", CoatRackRectAt(worldtest.Office().Pack, Point{10, 10}).H, 95, 105},
		// The shade at a figure's head.
		{"floor lamp", Def(worldtest.Office().Pack, FloorLamp).Visual.H, 95, 110},
		// A room its occupant steps into.
		{"phone booth", Def(worldtest.Office().Pack, PhoneBooth).Visual.H, 120, 135},
	} {
		if pct := c.h * 100 / CharacterSpriteH; pct < c.minPct || pct > c.maxPct {
			t.Errorf("%s: %dpx is %d%% of a figure, outside %d..%d%%", c.name, c.h, pct, c.minPct, c.maxPct)
		}
	}
}

func TestWaypointDepthBaselineIsItsGroundsSouthRow(t *testing.T) {
	pos := Point{40, 40}
	for _, kind := range []FurnitureKind{VendingMachine, Printer} {
		def := Def(worldtest.Office().Pack, kind)
		ground, ok := def.groundRect(PivotCenter, pos)
		if !ok {
			t.Fatalf("kind %d has a footprint", kind)
		}
		if got, want := SortRowAt(PivotCenter, pos, def.Visual.H), ground.TL.Y+ground.Size.H-1; got != want {
			t.Errorf("kind %d sorts on row %d, the row it stands on is %d", kind, got, want)
		}
	}
}
