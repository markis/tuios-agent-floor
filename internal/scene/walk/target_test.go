package walk

import (
	"fmt"
	"testing"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/route"
)

func fromPath(p string) agent.ID { return agent.FromParts("claude-code", p) }

func l240(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(layout.Full(240, 160), nil, 0)
	if !ok {
		t.Fatal("no layout")
	}
	return s
}

// pantryIndex is the first pantry waypoint's index in s.
func pantryIndex(s *layout.Scene) int {
	for i, w := range s.Waypoints {
		if w.Kind == layout.PantryWaypoint {
			return i
		}
	}
	return -1
}

// pose/pure/tests.rs personality_for derives from the id hash.
func TestPersonalityIsTheIDsHash(t *testing.T) {
	if got := personalityFor(agent.ID(100)); got != (personality{53, 0}) {
		t.Fatalf("100: %+v", got)
	}
	if got := personalityFor(agent.ID(65573)); got != (personality{42, 1}) {
		t.Fatalf("65573: %+v", got)
	}
}

// pose/pure/tests.rs:122 personality_varies_across_agents.
func TestPersonalityVariesAcrossAgents(t *testing.T) {
	seen := map[uint8]bool{}
	for i := range 20 {
		p := personalityFor(fromPath(fmt.Sprintf("/p/%d.jsonl", i)))
		seen[p.tripChancePct] = true
		if p.tripChancePct < 25 || p.tripChancePct > 60 {
			t.Fatalf("trip chance %d out of [25, 60]", p.tripChancePct)
		}
		if p.aimlessPrefPct > 70 {
			t.Fatalf("aimless pref %d above 70", p.aimlessPrefPct)
		}
	}
	if len(seen) < 5 {
		t.Fatalf("only %d distinct trip chances", len(seen))
	}
}

// pose/pure/tests.rs takes_trip and is_aimless_cycle pins (notes §2).
func TestTakesTripAndAmbles(t *testing.T) {
	if !takesTrip(agent.ID(100), 0) || takesTrip(agent.ID(100), 1) || takesTrip(agent.ID(199), 0) {
		t.Fatal("takesTrip pins")
	}
	if !isAimlessCycle(agent.ID(25600), 0) || isAimlessCycle(agent.ID(65573), 0) {
		t.Fatal("isAimlessCycle pins")
	}
}

// pose/pure/tests.rs:139 waypoint_index_for_cycle.
func TestWaypointIndexForCycle(t *testing.T) {
	if got := waypointIndexForCycle(agent.ID(10), 3, 4); got != 1 {
		t.Fatalf("got %d, want 1", got)
	}
	if got := waypointIndexForCycle(fromPath("/p/wp.jsonl"), 3, 0); got != 0 {
		t.Fatalf("empty range gave %d", got)
	}
}

// pose/pure/tests.rs:78 dwell_is_within_each_kinds_range.
func TestDwellIsWithinEachKindsRange(t *testing.T) {
	for _, c := range []struct {
		kind   layout.WaypointKind
		lo, hi uint64
	}{
		{layout.CouchWaypoint, 20000, 40000},
		{layout.MeetingSofaWaypoint, 20000, 40000},
		{layout.MeetingChairWaypoint, 20000, 40000},
		{layout.PantryWaypoint, 10000, 18000},
		{layout.PhoneBoothWaypoint, 8000, 30000},
		{layout.StandingDeskWaypoint, 8000, 30000},
		{layout.VendingMachineWaypoint, 4000, 8000},
		{layout.PrinterWaypoint, 4000, 8000},
		{layout.IslandWaypoint, 9000, 18000},
		{layout.SnackShelfWaypoint, 5000, 10000},
	} {
		for i := range 256 {
			d := dwellMS(c.kind, fromPath(fmt.Sprintf("/p/dwell%d.jsonl", i)))
			if d < c.lo || d >= c.hi {
				t.Fatalf("kind %v: dwell %d outside [%d, %d)", c.kind, d, c.lo, c.hi)
			}
		}
	}
}

// pose/pure/tests.rs:101 dwell_varies_across_agents.
func TestDwellVariesAcrossAgents(t *testing.T) {
	seen := map[uint64]bool{}
	for i := range 64 {
		seen[dwellMS(layout.CouchWaypoint, fromPath(fmt.Sprintf("/p/dwell%d.jsonl", i)))] = true
	}
	if len(seen) < 16 {
		t.Fatalf("only %d distinct couch dwells", len(seen))
	}
}

// pose/pure/tests.rs:109 the seated dwell and the cycle estimate agree.
func TestTheSeatedDwellAndTheCycleEstimateAgree(t *testing.T) {
	for i := range 128 {
		id := fromPath(fmt.Sprintf("/p/est%d.jsonl", i))
		s := seatedDwellMS(id)
		if s < 15000 || s >= 30000 {
			t.Fatalf("seated dwell %d outside [15000, 30000)", s)
		}
		if got := estWanderCycleMS(id); got != s+2*3500+18000 {
			t.Fatalf("estimate %d, want %d", got, s+2*3500+18000)
		}
	}
}

// notes §2 computed pins (pose/pure.rs:77-98 formulas, no reference test value).
func TestTheDwellsArePinned(t *testing.T) {
	for _, c := range []struct{ got, want uint64 }{
		{seatedDwellMS(agent.ID(0)), 27535},
		{dwellMS(layout.CouchWaypoint, agent.ID(0)), 24112},
		{dwellMS(layout.PantryWaypoint, agent.ID(0)), 14112},
		{estWanderCycleMS(agent.ID(0)), 52535},
		{seatedDwellMS(agent.ID(42)), 20413},
		{dwellMS(layout.CouchWaypoint, agent.ID(42)), 38107},
	} {
		if c.got != c.want {
			t.Errorf("got %d, want %d", c.got, c.want)
		}
	}
}

// pose/pure/tests.rs:145 the stale-resume gap varies across agents.
func TestTheStaleResumeGapVariesAcrossAgents(t *testing.T) {
	seen := map[uint64]bool{}
	for i := range 10 {
		g := staleResumeGapMS(fromPath(fmt.Sprintf("/p/gap%d.jsonl", i)))
		seen[g] = true
		if g < 7000 || g >= 13000 {
			t.Fatalf("gap %d outside [7000, 13000)", g)
		}
	}
	if len(seen) < 3 {
		t.Fatalf("only %d distinct gaps", len(seen))
	}
	if got := staleResumeGapMS(agent.ID(0x30000)); got != 7003 {
		t.Fatalf("gap(0x30000) = %d, want 7003", got)
	}
}

// pose/pure.rs:192-194 aimless_wander_seed.
func TestTheAimlessSeed(t *testing.T) {
	if aimlessWanderSeed(agent.ID(5), 0) != 5 || aimlessWanderSeed(agent.ID(5), 1) != 5^phi3Gamma {
		t.Fatal("seed pins")
	}
}

// pose/pure/tests.rs:46 the pantry walk destination is walkable.
func TestThePantryWalkDestinationIsWalkable(t *testing.T) {
	s := l120(t)
	pi := pantryIndex(s)
	if pi < 0 {
		t.Fatal("no pantry waypoint")
	}
	for i := range 8000 {
		id := fromPath(fmt.Sprintf("/p/pw%d.jsonl", i))
		for n := range uint64(300) {
			if takesTrip(id, n) && !isAimlessCycle(id, n) && waypointIndexForCycle(id, n, len(s.Waypoints)) == pi {
				d := resolveWanderTarget(id, n, s, s.HomeDesks[0], nil).dest
				if !s.Walkable.Walkable(d.X, d.Y) {
					t.Fatalf("dest %+v not walkable", d)
				}
				return
			}
		}
	}
	t.Fatal("no agent found")
}

// pose/pure/tests.rs:164 the waypoint choice changes across cycles.
func TestTheWaypointChoiceChangesAcrossCycles(t *testing.T) {
	s := l120(t)
	id := fromPath("/p/a.jsonl")
	xs := map[int]bool{}
	for n := range uint64(50) {
		if takesTrip(id, n) {
			xs[resolveWanderTarget(id, n, s, s.HomeDesks[0], nil).dest.X] = true
		}
	}
	if len(xs) < 2 {
		t.Fatalf("only %d distinct dest.X", len(xs))
	}
}

// pocketScene is l120 with only a 12x12 pocket walkable, reached from its center.
func pocketScene(t *testing.T) (*layout.Scene, layout.Point) {
	t.Helper()
	c := *l120(t)
	cx, cy := c.Corridor.X+c.Corridor.W-6, c.Corridor.Y+c.Corridor.H/2
	b := layout.NewMaskBuilder(c.BufW, c.BufH, c.Walkable.Routed())
	b.MarkBlocked(0, 0, c.BufW, cy-6, 0)
	b.MarkBlocked(0, cy+6, c.BufW, c.BufH-cy-6, 0)
	b.MarkBlocked(0, cy-6, cx-6, 12, 0)
	b.MarkBlocked(cx+6, cy-6, c.BufW-cx-6, 12, 0)
	c.Walkable = b.Freeze()
	c.Reachable = layout.ReachFromMask(c.Walkable, layout.Point{X: cx, Y: cy})
	return &c, layout.Point{X: cx, Y: cy}
}

// pose/pure/tests.rs:186 the aimless fallback scans the midline.
func TestTheAimlessFallbackScansTheMidline(t *testing.T) {
	c, _ := pocketScene(t)
	for seed := range uint64(16) {
		d := pickAimlessDest(c, seed, c.HomeDesks[0])
		if !c.Walkable.Walkable(d.X, d.Y) || !c.Reachable.Reaches(d) {
			t.Fatalf("seed %d: %+v not walkable and reached", seed, d)
		}
		if again := pickAimlessDest(c, seed, c.HomeDesks[0]); again != d {
			t.Fatalf("seed %d: %+v then %+v", seed, d, again)
		}
	}
}

// blockedScene is s with every pixel blocked and reach from seed.
func blockedScene(s *layout.Scene, seed layout.Point) *layout.Scene {
	c := *s
	b := layout.NewMaskBuilder(c.BufW, c.BufH, c.Walkable.Routed())
	b.MarkBlocked(0, 0, c.BufW, c.BufH, 0)
	c.Walkable = b.Freeze()
	c.Reachable = layout.ReachFromMask(c.Walkable, seed)
	return &c
}

// pose/pure/tests.rs:225 a blocked floor ambles to the desk anchor.
func TestABlockedFloorAmblesToTheDeskAnchor(t *testing.T) {
	base := l120(t)
	c := blockedScene(base, base.DoorThreshold)
	d0 := c.HomeDesks[0]
	want := layout.DeskWalkAnchorFacing(d0.At, d0.Facing, c.Inner)
	for seed := range uint64(8) {
		if got := pickAimlessDest(c, seed, d0); got != want {
			t.Fatalf("seed %d: %+v, want %+v", seed, got, want)
		}
	}
}

// walk/tests.rs:824 a boxed-in waypoint ambles instead.
func TestABoxedInWaypointAmblesInstead(t *testing.T) {
	c := blockedScene(l120(t), layout.Point{})
	for i := range 2000 {
		id := fromPath(fmt.Sprintf("/p/boxed_%d.jsonl", i))
		if takesTrip(id, 0) && !isAimlessCycle(id, 0) {
			if resolveWanderTarget(id, 0, c, c.HomeDesks[0], nil).named {
				t.Fatal("a boxed-in waypoint stayed named")
			}
			return
		}
	}
	t.Fatal("no agent found")
}

// walk/tests.rs:855 a named target has a seat exactly when it is sat on.
func TestANamedTargetHasASeatExactlyWhenItIsSatOn(t *testing.T) {
	s := l240(t)
	var seated, standing bool
	for i := range 5000 {
		id := fromPath(fmt.Sprintf("/p/seatpin_%d.jsonl", i))
		if !takesTrip(id, 0) || isAimlessCycle(id, 0) {
			continue
		}
		tg := resolveWanderTarget(id, 0, s, s.HomeDesks[0], nil)
		if !tg.named {
			continue
		}
		occ := layout.Def(tg.kind.Kind()).OccupiesPos
		if (tg.seat != nil) != occ {
			t.Fatalf("kind %v: seat %v, occupies %v", tg.kind, tg.seat, occ)
		}
		seated = seated || occ
		standing = standing || !occ
	}
	if !seated || !standing {
		t.Fatalf("sweep saw seated=%v standing=%v", seated, standing)
	}
}

// walk/tests.rs:954 a claimed seat sends the agent to the next seat.
func TestAClaimedSeatSendsTheAgentToTheNextSeat(t *testing.T) {
	s := l240(t)
	meeting := func(k layout.WaypointKind) bool {
		return k == layout.MeetingSofaWaypoint || k == layout.MeetingChairWaypoint
	}
	for i := range 5000 {
		id := fromPath(fmt.Sprintf("/p/probe_%d.jsonl", i))
		if !takesTrip(id, 0) || isAimlessCycle(id, 0) {
			continue
		}
		tg := resolveWanderTarget(id, 0, s, s.HomeDesks[0], nil)
		if !tg.named || !meeting(tg.kind) {
			continue
		}
		next := (tg.waypoint + 1) % len(s.Waypoints)
		if !s.Waypoints[next].HasRoom || s.Waypoints[next].RoomID != s.Waypoints[tg.waypoint].RoomID {
			continue
		}
		var claims spotClaims
		claims.claim(tg.waypoint)
		got := resolveWanderTarget(id, 0, s, s.HomeDesks[0], claims)
		if !got.named || got.waypoint == tg.waypoint || !meeting(got.kind) ||
			s.Waypoints[got.waypoint].RoomID != s.Waypoints[tg.waypoint].RoomID {
			t.Fatalf("claimed %d, got %+v", tg.waypoint, got)
		}
		return
	}
	t.Fatal("no probe found")
}

func TestSpotClaimsAreIdempotent(t *testing.T) {
	var c spotClaims
	c.claim(3)
	c.claim(3)
	if len(c) != 1 || !c.holds(3) || c.holds(2) {
		t.Fatalf("claims %v", c)
	}
}

// pathfind/tests.rs:252 every aimless destination is routable from its desk.
func TestEveryAimlessDestinationIsRoutableFromItsDesk(t *testing.T) {
	for _, sz := range [][2]int{{96, 70}, {120, 96}, {160, 120}, {192, 158}, {240, 160}} {
		for floor := range 10 {
			s, ok := layout.Compute(layout.Full(sz[0], sz[1]), nil, layout.FloorSeed(floor))
			if !ok {
				continue
			}
			seen := map[[2]layout.Point]bool{}
			for _, desk := range []layout.HomeDesk{s.HomeDesks[0], s.HomeDesks[len(s.HomeDesks)-1]} {
				anchor := layout.DeskWalkAnchorFacing(desk.At, desk.Facing, s.Inner)
				for a := range 32 {
					id := agent.FromParts("probe", fmt.Sprintf("agent-%d", a))
					for n := range uint64(8) {
						dest := pickAimlessDest(s, aimlessWanderSeed(id, n), desk)
						if dest == anchor {
							continue
						}
						for _, d := range []layout.HomeDesk{s.HomeDesks[0], s.HomeDesks[len(s.HomeDesks)-1]} {
							origin, _ := deskLegEndpoint(d, s)
							k := [2]layout.Point{origin, dest}
							if seen[k] {
								continue
							}
							seen[k] = true
							if _, found := route.FindPath(s.Walkable, nil, origin, dest, dest); !found {
								t.Fatalf("%v floor %d: no path %+v -> %+v", sz, floor, origin, dest)
							}
						}
					}
				}
			}
		}
	}
}

// walk/mod.rs:111-119 carries_coffee.
func TestOnlyANamedPantryTripCarriesCoffee(t *testing.T) {
	for _, c := range []struct {
		tg   target
		want bool
	}{
		{target{named: true, kind: layout.PantryWaypoint}, true},
		{target{named: true, kind: layout.CouchWaypoint}, false},
		{target{kind: layout.PantryWaypoint}, false},
	} {
		if got := c.tg.carriesCoffee(); got != c.want {
			t.Errorf("%+v: %v", c.tg, got)
		}
	}
}
