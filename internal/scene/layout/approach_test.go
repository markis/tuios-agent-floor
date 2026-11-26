package layout

import (
	"slices"
	"testing"

	"tuios-office/internal/scene/art"
)

// isSeat reports whether an agent stands ON a waypoint of kind.
func isSeat(kind WaypointKind) bool {
	return slices.Contains([]WaypointKind{CouchWaypoint, MeetingSofaWaypoint, MeetingChairWaypoint, IslandWaypoint}, kind)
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
	booth := Def(PhoneBooth)
	ext, ok := approachClearanceExtent(PhoneBooth, Size{})
	if !ok {
		t.Fatal("booth is an approachable obstacle")
	}
	if ext.H != booth.Visual.H {
		t.Errorf("stand clearance must use the visual height %d, not the footprint's: %d", booth.Visual.H, ext.H)
	}
	if ext.H <= booth.Footprint.H {
		t.Errorf("visual extent %d must exceed the shallow footprint's %d", ext.H, booth.Footprint.H)
	}
	if ext, ok := approachClearanceExtent(StandingDesk, Size{}); !ok || ext.H != Def(StandingDesk).Visual.H {
		t.Errorf("standing desk: %v %v", ext, ok)
	}
}

// maskWithObstacle is an open 100x100 mask with a centered obstacle stamped with
// the pad the mask gives a waypoint.
func maskWithObstacle(pos Point, fw, fh int) *Mask {
	b := newOpen(100, 100)
	b.MarkBlocked(pos.X-fw/2, pos.Y-fh/2, fw, fh, Def(Pantry).Pad)
	return b.Freeze()
}

func TestPantryStandIsWalkableAndOffCenter(t *testing.T) {
	pos := Point{50, 50}
	m := maskWithObstacle(pos, 32, 10)
	reach := ReachFromMask(m, Point{5, 5})
	s := standPoint(PantryWaypoint, pos, Size{32, 10}, m, Point{50, 8}, art.South, reach)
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
		return standPoint(PantryWaypoint, pos, Size{32, 10}, m, origin, art.South, reach)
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
	for _, kind := range []WaypointKind{CouchWaypoint, MeetingSofaWaypoint, MeetingChairWaypoint} {
		if got := standPoint(kind, pos, Size{}, m, Point{10, 10}, art.South, reach); got != pos {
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
				s := l.StandPoint(wp.Kind, wp.Pos, origin, wp.Facing)
				if isSeat(wp.Kind) {
					if s != wp.Pos {
						t.Errorf("seed %d: kind %d should pass through", seed, wp.Kind)
					}
				} else if !l.Walkable.Walkable(s.X, s.Y) || s == wp.Pos {
					t.Errorf("%v seed %d: kind %d stand %v not a walkable off-center cell (center %v)", size, seed, wp.Kind, s, wp.Pos)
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
			l, ok := Compute(Full(size.W, size.H), new(6), seed)
			if !ok {
				continue
			}
			for _, desk := range l.HomeDesks {
				for _, wp := range l.Waypoints {
					if isSeat(wp.Kind) {
						continue
					}
					s := l.StandPoint(wp.Kind, wp.Pos, desk.At, wp.Facing)
					if s == wp.Pos {
						continue // "no valid approach" sentinel
					}
					if !l.Walkable.Walkable(s.X, s.Y) {
						t.Errorf("%v seed %d: kind %d stand %v not walkable", size, seed, wp.Kind, s)
					}
					if !l.Reachable.Reaches(s) {
						t.Errorf("%v seed %d: kind %d stand %v not coarse-reachable", size, seed, wp.Kind, s)
					}
					def := Def(wp.Kind.Kind())
					if d := sideOf(wp.Pos, s); !def.Approach.Allows(wp.Facing, d.dx, d.dy) {
						t.Errorf("%v seed %d: kind %d stand %v on a FORBIDDEN side %v", size, seed, wp.Kind, s, d)
					}
					// Read the visual from an INDEPENDENT authority, not
					// approachClearanceExtent, which places the cell: a regression there
					// would shift both together.
					visual := def.Visual
					if wp.Kind == PantryWaypoint {
						visual = l.PantryCounterSize()
					}
					half, off := visual.H/2, abs(s.Y-wp.Pos.Y)
					if s.X != wp.Pos.X {
						half, off = visual.W/2, abs(s.X-wp.Pos.X)
					}
					if off < half+def.StandClearance() {
						t.Errorf("%v seed %d: kind %d stand %v sits INSIDE its visual (off %d < half %d + clearance %d)",
							size, seed, wp.Kind, s, off, half, def.StandClearance())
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
	counter := Size{4, 4}
	m := maskWithObstacle(pos, counter.W, counter.H)
	// Seeded from the far-open corner, so the reach filter is a no-op.
	reach := ReachFromMask(m, Point{90, 90})
	s := standPoint(PantryWaypoint, pos, counter, m, Point{0, 0}, art.South, reach)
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
	s := standPoint(VendingMachineWaypoint, pos, Size{}, m, Point{50, 5}, art.South, reach)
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
	s := approachPoint(MeetingSofa, pos, art.South, Size{}, m, Point{50, 5}, reach)
	if s == pos || !reach.Reaches(s) {
		t.Errorf("got %v", s)
	}
	if s.X == pos.X && s.Y < pos.Y {
		t.Errorf("south-facing sofa back is north, must not approach due-north: %v", s)
	}
	n := approachPoint(MeetingSofa, pos, art.North, Size{}, m, Point{50, 95}, reach)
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
			l, ok := Compute(Full(size.W, size.H), new(4), seed)
			if !ok {
				continue
			}
			for _, desk := range l.HomeDesks {
				for _, wp := range l.Waypoints {
					def := Def(wp.Kind.Kind())
					if !def.OccupiesPos {
						continue
					}
					a := l.ApproachPoint(wp.Kind.Kind(), wp.Pos, desk.At, wp.Facing)
					if a == wp.Pos {
						continue // skip sentinel
					}
					if d := sideOf(wp.Pos, a); !def.Approach.Allows(wp.Facing, d.dx, d.dy) {
						t.Errorf("%v seed %d: kind %d at %v (facing %d) approach %v is on a FORBIDDEN side %v, a back-approach was chosen",
							size, seed, wp.Kind, wp.Pos, wp.Facing, a, d)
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
	if s := approachPoint(MeetingSofa, pos, art.North, Size{}, m, Point{50, 95}, reach); s != pos {
		t.Errorf("only the backrest side is reachable: no valid approach, return pos (skip), got %v", s)
	}
}

func TestDefFootprintMatchesObstacleFootprint(t *testing.T) {
	for _, kind := range WaypointKinds {
		if kind == PantryWaypoint {
			continue
		}
		def := Def(kind.Kind())
		if fp, ok := obstacleFootprint(kind, Size{32, 10}); ok != def.HasFootprint || fp != def.Footprint {
			t.Errorf("kind %d: the table's footprint %v must equal the obstacle's %v", kind, def.Footprint, fp)
		}
	}
	if fp, ok := obstacleFootprint(PantryWaypoint, Size{32, 10}); !ok || fp != (Size{32, 10}) {
		t.Errorf("the pantry's is its counter's size: %v %v", fp, ok)
	}
}

func TestApproachableObstacleResolvesClearanceExtent(t *testing.T) {
	for _, kind := range WaypointKinds {
		def := Def(kind.Kind())
		if (def.HasFootprint || kind == PantryWaypoint) && !def.OccupiesPos {
			if _, ok := approachClearanceExtent(kind.Kind(), Size{32, 10}); !ok {
				t.Errorf("kind %d: an approachable obstacle must resolve a clearance extent", kind)
			}
		}
	}
}

// A zero range would silently collapse the dwell jitter.
func TestDwellRangeIsNonzero(t *testing.T) {
	for _, kind := range WaypointKinds {
		if Def(kind.Kind()).Dwell.RangeMS <= 0 {
			t.Errorf("kind %d: dwell range must be positive", kind)
		}
	}
}

func TestPodAndWaypointTwinsResolveToOneFurnitureRow(t *testing.T) {
	for _, c := range []struct {
		pod PodDecor
		wp  WaypointKind
	}{{PodPhoneBooth, PhoneBoothWaypoint}, {PodStandingDesk, StandingDeskWaypoint}} {
		if c.pod.Kind() != c.wp.Kind() {
			t.Errorf("pod %d and waypoint %d must share one furniture row", c.pod, c.wp)
		}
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

func TestWaypointKindAllIsUniqueAndComplete(t *testing.T) {
	seen := map[WaypointKind]bool{}
	for _, k := range WaypointKinds {
		if seen[k] {
			t.Errorf("kind %d listed twice", k)
		}
		seen[k] = true
	}
	if len(WaypointKinds) != 10 || !seen[SnackShelfWaypoint] {
		t.Errorf("a waypoint kind was added or removed: %d listed", len(WaypointKinds))
	}
}
