package layout

import (
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// isSeat reports whether an agent stands ON w.
func isSeat(w Waypoint) bool {
	return isA(w, Couch) || isA(w, MeetingSofa) || isA(w, MeetingChair) || isA(w, IslandStand)
}

// sideOf is the unit direction from pos to p along the axis they differ most
// on.
func sideOf(pos, p Point) dir {
	dx, dy := p.X-pos.X, p.Y-pos.Y
	if abs(dx) >= abs(dy) {
		return dir{sign(dx), 0}
	}
	return dir{0, sign(dy)}
}

func sign(v int) int {
	switch {
	case v < 0:
		return -1
	case v > 0:
		return 1
	}
	return 0
}

func TestOverhangingObstacleStandClearanceUsesVisualNotFootprint(t *testing.T) {
	pack := worldtest.Office().Pack
	booth := Def(pack, PhoneBooth)
	ext, ok := approachClearanceExtent(booth)
	if !ok {
		t.Fatal("booth is an approachable obstacle")
	}
	if ext.H != booth.Visual.H {
		t.Errorf("stand clearance must use the visual height %d, not the footprint's: %d", booth.Visual.H, ext.H)
	}
	if ext.H <= booth.Footprint.H {
		t.Errorf("visual extent %d must exceed the shallow footprint's %d", ext.H, booth.Footprint.H)
	}
	if ext, ok := approachClearanceExtent(Def(pack, StandingDesk)); !ok || ext.H != Def(pack, StandingDesk).Visual.H {
		t.Errorf("standing desk: %v %v", ext, ok)
	}
}

// maskWithObstacle is an open 100x100 mask with a centered obstacle stamped with
// the pad the mask gives a waypoint.
func maskWithObstacle(pos Point, fw, fh int) *Mask {
	b := newOpen(100, 100)
	b.MarkBlocked(pos.X-fw/2, pos.Y-fh/2, fw, fh, Def(worldtest.Office().Pack, Pantry).Pad)
	return b.Freeze()
}

func TestPantryStandIsWalkableAndOffCenter(t *testing.T) {
	pos := Point{50, 50}
	m := maskWithObstacle(pos, 32, 10)
	reach := ReachFromMask(m, Point{5, 5})
	s := standPoint(Def(worldtest.Office().Pack, Pantry), pos, m, Point{50, 8}, art.South, reach)
	if !m.Walkable(s.X, s.Y) || s == pos {
		t.Errorf("stand cell %v must be walkable and off the blocked center", s)
	}
	if s.Y >= pos.Y {
		t.Errorf("north origin, north stand, got %v", s)
	}
}

func TestPantryStandFollowsOriginSide(t *testing.T) {
	pos := Point{50, 50}
	m := maskWithObstacle(pos, 32, 10)
	reach := ReachFromMask(m, Point{5, 5})
	stand := func(origin Point) Point {
		return standPoint(Def(worldtest.Office().Pack, Pantry), pos, m, origin, art.South, reach)
	}
	if s := stand(Point{50, 95}); s.Y <= pos.Y {
		t.Errorf("south origin, south stand, got %v", s)
	}
	if s := stand(Point{98, 50}); s.X <= pos.X {
		t.Errorf("east origin, east stand, got %v", s)
	}
}

func TestSeatKindsPassThroughPos(t *testing.T) {
	pos := Point{50, 50}
	m := maskWithObstacle(pos, 20, 7)
	reach := ReachFromMask(m, Point{10, 10})
	for _, kind := range []FurnitureKind{Couch, MeetingSofa, MeetingChair} {
		if got := standPoint(Def(worldtest.Office().Pack, kind), pos, m, Point{10, 10}, art.South, reach); got != pos {
			t.Errorf("kind %d: pos is already the seat cell, got %v", kind, got)
		}
	}
}

// Seat kinds return their on-furniture seat cell, which IS blocked, so they are
// excluded from the walkability assertion. 160x150 is the size at which the
// vending machine and printer spawn, so their stand cells are covered too.
func TestRealLayoutStandPointsAreWalkable(t *testing.T) {
	for _, size := range []Size{{160, 120}, {160, 150}} {
		for seed := range uint64(5) {
			l := mustCompute(t, Full(size.W, size.H), new(6), seed)
			origin := Point{}
			if len(l.HomeDesks) > 0 {
				origin = l.HomeDesks[0].At
			}
			for _, wp := range l.Waypoints {
				s := l.Stand(&wp, origin)
				if isSeat(wp) {
					if s != wp.Pos {
						t.Errorf("seed %d: %s should pass through", seed, wp.Piece.Name)
					}
				} else if !l.Walkable.Walkable(s.X, s.Y) || s == wp.Pos {
					t.Errorf("%v seed %d: %s stand %v not a walkable off-center cell (center %v)", size, seed, wp.Piece.Name, s, wp.Pos)
				}
			}
		}
	}
}

// The obstacle branch's real invariants: standPoint delegates to approachPoint,
// so an equality assert would be a tautology.
func TestRealLayoutObstacleStandIsAReachableAllowedOffVisualCell(t *testing.T) {
	for _, size := range []Size{{160, 120}, {192, 160}, {240, 160}, {256, 200}, {200, 140}} {
		for seed := range uint64(16) {
			l, ok := Compute(worldtest.Office().Pack, Full(size.W, size.H), new(6), seed)
			if !ok {
				continue
			}
			for _, desk := range l.HomeDesks {
				for _, wp := range l.Waypoints {
					if isSeat(wp) {
						continue
					}
					s := l.Stand(&wp, desk.At)
					if s == wp.Pos {
						continue // "no valid approach" sentinel
					}
					if !l.Walkable.Walkable(s.X, s.Y) {
						t.Errorf("%v seed %d: %s stand %v not walkable", size, seed, wp.Piece.Name, s)
					}
					if !l.Reachable.Reaches(s) {
						t.Errorf("%v seed %d: %s stand %v not coarse-reachable", size, seed, wp.Piece.Name, s)
					}
					def := defOf(wp.Piece)
					if d := sideOf(wp.Pos, s); !def.Approach.Allows(wp.Facing, d.dx, d.dy) {
						t.Errorf("%v seed %d: %s stand %v on a FORBIDDEN side %v", size, seed, wp.Piece.Name, s, d)
					}
					// Read the visual from an INDEPENDENT authority, not
					// approachClearanceExtent, which places the cell: a regression there
					// would shift both together. The counter's is the room's, which
					// the painter draws.
					visual := def.Visual
					if isA(wp, Pantry) {
						visual = l.Pantry.CounterSize
					}
					half, off := visual.H/2, abs(s.Y-wp.Pos.Y)
					if s.X != wp.Pos.X {
						half, off = visual.W/2, abs(s.X-wp.Pos.X)
					}
					if off < half+def.StandClearance() {
						t.Errorf("%v seed %d: %s stand %v sits INSIDE its visual (off %d < half %d + clearance %d)",
							size, seed, wp.Piece.Name, s, off, half, def.StandClearance())
					}
				}
			}
		}
	}
}

// pos this close to (0,0) drives the N/W probe below 0 before any walkable cell
// is found, exercising the negative-coordinate break.
func TestStandPointBreaksOnNegativeCoordsNearTheOriginCorner(t *testing.T) {
	pos := Point{2, 2}
	counter := Def(worldtest.Office().Pack, Pantry)
	counter.Visual, counter.Footprint = Size{4, 4}, Size{4, 4}
	m := maskWithObstacle(pos, counter.Visual.W, counter.Visual.H)
	// Seeded from the far-open corner, so the reach filter is a no-op.
	reach := ReachFromMask(m, Point{90, 90})
	s := standPoint(counter, pos, m, Point{0, 0}, art.South, reach)
	if !m.Walkable(s.X, s.Y) {
		t.Errorf("stand cell %v must be walkable", s)
	}
	if s.X <= pos.X && s.Y <= pos.Y {
		t.Errorf("N/W scans go negative and break, so an E or S cell wins, got %v", s)
	}
}

// A vending machine recessed into a wall: everything down to y=54 is blocked,
// so N/E/W are walled and only the south side is open.
func TestPicksOnlyOpenSideWhenWalled(t *testing.T) {
	pos := Point{50, 50}
	b := newOpen(100, 100)
	b.MarkBlocked(0, 0, 100, 54, 0)
	m := b.Freeze()
	reach := ReachFromMask(m, Point{50, 80})
	s := standPoint(Def(worldtest.Office().Pack, VendingMachine), pos, m, Point{50, 5}, art.South, reach)
	if !m.Walkable(s.X, s.Y) || s.Y <= pos.Y {
		t.Errorf("only south is open, got %v", s)
	}
}

// Open field, so the reachability filter is a no-op and only the allowed-side
// (no-back) rule is under test.
func TestApproachPointSeatNeverApproachesThroughTheBack(t *testing.T) {
	pos := Point{50, 50}
	m := newOpen(100, 100).Freeze()
	reach := ReachFromMask(m, Point{5, 5})
	s := approachPoint(Def(worldtest.Office().Pack, MeetingSofa), pos, art.South, m, Point{50, 5}, reach)
	if s == pos || !reach.Reaches(s) {
		t.Errorf("got %v", s)
	}
	if s.X == pos.X && s.Y < pos.Y {
		t.Errorf("south-facing sofa back is north, must not approach due-north: %v", s)
	}
	n := approachPoint(Def(worldtest.Office().Pack, MeetingSofa), pos, art.North, m, Point{50, 95}, reach)
	if n == pos || !reach.Reaches(n) {
		t.Errorf("got %v", n)
	}
	if n.X == pos.X && n.Y > pos.Y {
		t.Errorf("north-facing sofa back is south, must not approach due-south: %v", n)
	}
}

func TestSeatApproachIsNeverBehindTheBackrestOnRealLayouts(t *testing.T) {
	for _, size := range []Size{{120, 96}, {160, 120}, {192, 160}, {240, 160}} {
		for seed := range uint64(4) {
			l, ok := Compute(worldtest.Office().Pack, Full(size.W, size.H), new(4), seed)
			if !ok {
				continue
			}
			for _, desk := range l.HomeDesks {
				for _, wp := range l.Waypoints {
					def := defOf(wp.Piece)
					if !def.OccupiesPos {
						continue
					}
					a := l.Approach(&wp, desk.At)
					if a == wp.Pos {
						continue // skip sentinel
					}
					if d := sideOf(wp.Pos, a); !def.Approach.Allows(wp.Facing, d.dx, d.dy) {
						t.Errorf("%v seed %d: %s at %v (facing %d) approach %v is on a FORBIDDEN side %v, a back-approach was chosen",
							size, seed, wp.Piece.Name, wp.Pos, wp.Facing, a, d)
					}
				}
			}
		}
	}
}

// A North-facing sofa boxed in on its three ALLOWED sides, with ONLY the south
// backrest side opening onto a reachable corridor: there is NO valid approach,
// not even as a last resort.
func TestApproachPointSeatNeverApproachesFromTheBackEvenWhenWalledIn(t *testing.T) {
	pos := Point{50, 50}
	b := newOpen(100, 100)
	b.MarkBlocked(0, 0, 100, 100, 0)
	b.markWalkable(48, 54, 5, 44) // a corridor SOUTH, behind the backrest
	m := b.Freeze()
	reach := ReachFromMask(m, Point{50, 90})
	if s := approachPoint(Def(worldtest.Office().Pack, MeetingSofa), pos, art.North, m, Point{50, 95}, reach); s != pos {
		t.Errorf("only the backrest side is reachable: no valid approach, return pos (skip), got %v", s)
	}
}

// waypointEntries is every entry today's office rests a stop at: each stop
// kind's, and the compact counter.
var waypointEntries = []string{
	CatalogName(Couch), CatalogName(Pantry), pantryCounterSmallEntry, CatalogName(PhoneBooth),
	CatalogName(StandingDesk), CatalogName(VendingMachine), CatalogName(Printer), CatalogName(MeetingSofa),
	CatalogName(MeetingChair), CatalogName(IslandStand), CatalogName(SnackShelf),
}

// The mask stamps a stop's own ground, padded: a counter's is the strip its
// base stands on, the whole width of its sprite and 3 rows deep at its south
// edge, while a visitor stands clear of the whole sprite.
func TestTheMaskStampsACountersBaseAndAStopsGround(t *testing.T) {
	pos := Point{50, 50}
	bare := bareObstacles(100, 100)
	base := buildWalkableMask(&bare)
	for _, c := range []struct {
		name string
		// box is the rect the stop blocks, its pad included.
		box Bounds
	}{
		{"pantry_counter", Bounds{50 - 16 - 1, 50 - 5 + 10 - 3 - 1, 32 + 2, 3 + 2}},
		{"pantry_counter_small", Bounds{50 - 10 - 1, 50 - 4 + 8 - 3 - 1, 20 + 2, 3 + 2}},
		{"vending_machine", Bounds{50 - 3 - 1, 50 - 6 + 13 - 3 - 1, 7 + 2, 3 + 2}},
		{"couch_seat", Bounds{50 - 4 - 1, 50 - 3 - 1, 8 + 2, 7 + 2}},
		{"meeting_chair", Bounds{}},
		{"island_stand", Bounds{}},
	} {
		obs := bareObstacles(100, 100)
		obs.waypoints = []Waypoint{{Pos: pos, Facing: art.South, Piece: catalogEntry(worldtest.Office().Pack, c.name)}}
		got := buildWalkableMask(&obs)
		for y := range 100 {
			for x := range 100 {
				stamped := base.Walkable(x, y) && !got.Walkable(x, y)
				if want := c.box.Contains(Point{x, y}); stamped != want {
					t.Errorf("%s: (%d,%d) stamped %v, want %v", c.name, x, y, stamped, want)
				}
			}
		}
	}
}

// Every stop a visitor stands beside has a ground to stand clear of.
func TestApproachableObstacleResolvesClearanceExtent(t *testing.T) {
	for _, name := range waypointEntries {
		def := defOf(catalogEntry(worldtest.Office().Pack, name))
		if !def.OccupiesPos {
			if _, ok := approachClearanceExtent(def); !ok {
				t.Errorf("%s: an approachable obstacle must resolve a clearance extent", name)
			}
		}
	}
}

// A zero range would silently collapse the dwell jitter.
func TestDwellRangeIsNonzero(t *testing.T) {
	for _, name := range waypointEntries {
		if defOf(catalogEntry(worldtest.Office().Pack, name)).Dwell.RangeMS <= 0 {
			t.Errorf("%s: dwell range must be positive", name)
		}
	}
}

// A pod piece whose entry has a dwell is also a stop, resting at that same
// entry; the rest are decor alone.
func TestPodAndWaypointTwinsResolveToOneFurnitureRow(t *testing.T) {
	stops := map[PodDecor]bool{}
	for floor := range 10 {
		s := mustCompute(t, Full(226, 150), nil, FloorSeed(floor))
		for _, d := range s.PodDecor {
			entry := CatalogName(d.Kind.Kind())
			i := slices.IndexFunc(s.Waypoints, func(w Waypoint) bool { return w.Pos == d.Pos && w.Piece.Name == entry })
			want := d.Kind == PodPhoneBooth || d.Kind == PodStandingDesk
			if got := i >= 0; got != want {
				t.Errorf("floor %d: pod %s at %v is a stop: %v, want %v", floor, entry, d.Pos, got, want)
			}
			stops[d.Kind] = stops[d.Kind] || i >= 0
		}
	}
	if !stops[PodPhoneBooth] || !stops[PodStandingDesk] {
		t.Errorf("premise: no phone booth or no standing desk among the pods: %v", stops)
	}
}

func TestTheSeatScanStepsThroughADeadEdgeButNeverHopsASecondObstacle(t *testing.T) {
	b := newOpen(40, 40)
	// Seat body rows 19-20, a 1-cell pocket at row 21 sealed on all four sides
	// (walkable, unreachable), a second body rows 22-23, floor beyond.
	b.MarkBlocked(8, 19, 5, 2, 0)
	b.MarkBlocked(8, 22, 5, 2, 0)
	b.MarkBlocked(9, 21, 1, 1, 0)
	b.MarkBlocked(11, 21, 1, 1, 0)
	m := b.Freeze()
	reach := ReachFromMask(m, Point{2, 2})
	seat := Point{10, 18}
	if !m.Walkable(10, 21) {
		t.Error("the pocket cell is walkable")
	}
	if reach.Reaches(Point{10, 21}) {
		t.Error("the sealed pocket must be coarse-unreachable, or the rig proves nothing")
	}
	if p, ok := firstReachableOnSide(m, reach, seat, 0, 1); ok {
		t.Errorf("the scan must stop at the blocked pixel ending the run, not reach the far floor past a second obstacle: %v", p)
	}
	if p, ok := firstReachableOnSide(m, reach, seat, 0, -1); !ok || p != (Point{10, 17}) {
		t.Errorf("an unobstructed side returns its first reachable cell: %v %v", p, ok)
	}
}

// Today's office rests its stops at the eleven entries, every one of them
// somewhere, and at nothing else.
func TestTodaysStopsRestAtTheirElevenEntries(t *testing.T) {
	seen := map[string]bool{}
	for _, size := range []Size{{100, 80}, {168, 116}, {226, 150}, {320, 200}} {
		for floor := range 10 {
			s, ok := Compute(worldtest.Office().Pack, Full(size.W, size.H), nil, FloorSeed(floor))
			if !ok {
				continue
			}
			for _, w := range s.Waypoints {
				if !slices.Contains(waypointEntries, w.Piece.Name) {
					t.Errorf("%v floor %d: a stop rests at %q", size, floor, w.Piece.Name)
				}
				seen[w.Piece.Name] = true
			}
		}
	}
	for _, name := range waypointEntries {
		if !seen[name] {
			t.Errorf("no stop rests at %q", name)
		}
	}
}
