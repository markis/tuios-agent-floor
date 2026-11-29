package walk

import (
	"fmt"
	"testing"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

func fromPath(p string) agent.ID { return agent.FromParts("claude-code", p) }

func l240(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(240, 160), nil, 0)
	if !ok {
		t.Fatal("no layout")
	}
	return s
}

// pantryIndex is the first pantry waypoint's index in s: its counter, large or
// small.
func pantryIndex(s *layout.Scene) int {
	for i, w := range s.Waypoints {
		if w.Piece.Name == "pantry_counter" || w.Piece.Name == "pantry_counter_small" {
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
		piece  string
		lo, hi uint64
	}{
		{"couch_seat", 20000, 40000},
		{"meeting_sofa_seat", 20000, 40000},
		{"meeting_chair", 20000, 40000},
		{"pantry_counter", 10000, 18000},
		{"phone_booth", 8000, 30000},
		{"standing_desk", 8000, 30000},
		{"vending_machine", 4000, 8000},
		{"printer", 4000, 8000},
		{"island_stand", 9000, 18000},
		{"snack_shelf", 5000, 10000},
	} {
		for i := range 256 {
			d := dwellMS(catalogPiece(c.piece), fromPath(fmt.Sprintf("/p/dwell%d.jsonl", i)))
			if d < c.lo || d >= c.hi {
				t.Fatalf("%s: dwell %d outside [%d, %d)", c.piece, d, c.lo, c.hi)
			}
		}
	}
}

// pose/pure/tests.rs:101 dwell_varies_across_agents.
func TestDwellVariesAcrossAgents(t *testing.T) {
	seen := map[uint64]bool{}
	for i := range 64 {
		seen[dwellMS(catalogPiece("couch_seat"), fromPath(fmt.Sprintf("/p/dwell%d.jsonl", i)))] = true
	}
	if len(seen) < 16 {
		t.Fatalf("only %d distinct couch dwells", len(seen))
	}
}

// pose/pure/tests.rs:109 the seated dwell and the cycle estimate agree.
func TestTheSeatedDwellAndTheCycleEstimateAgree(t *testing.T) {
	for i := range 128 {
		id := fromPath(fmt.Sprintf("/p/est%d.jsonl", i))
		s := seatedDwellMS(worldtest.Office().Pack, id)
		if s < 15000 || s >= 30000 {
			t.Fatalf("seated dwell %d outside [15000, 30000)", s)
		}
		if got := estWanderCycleMS(worldtest.Office().Pack, id); got != s+2*3500+18000 {
			t.Fatalf("estimate %d, want %d", got, s+2*3500+18000)
		}
	}
}

// notes §2 computed pins (pose/pure.rs:77-98 formulas, no reference test value).
func TestTheDwellsArePinned(t *testing.T) {
	for _, c := range []struct{ got, want uint64 }{
		{seatedDwellMS(worldtest.Office().Pack, agent.ID(0)), 27535},
		{dwellMS(catalogPiece("couch_seat"), agent.ID(0)), 24112},
		{dwellMS(catalogPiece("pantry_counter"), agent.ID(0)), 14112},
		{estWanderCycleMS(worldtest.Office().Pack, agent.ID(0)), 52535},
		{seatedDwellMS(worldtest.Office().Pack, agent.ID(42)), 20413},
		{dwellMS(catalogPiece("couch_seat"), agent.ID(42)), 38107},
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
func pocketScene(t *testing.T) *layout.Scene {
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
	return &c
}

// pose/pure/tests.rs:186 the aimless fallback scans the midline.
func TestTheAimlessFallbackScansTheMidline(t *testing.T) {
	c := pocketScene(t)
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
	want := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, d0.At, d0.Facing, c.Inner)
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
		occ := tg.piece.Occupies
		if (tg.seat != nil) != occ {
			t.Fatalf("%s: seat %v, occupies %v", tg.piece.Name, tg.seat, occ)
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
	meeting := func(p *art.Furniture) bool {
		return p.Name == "meeting_sofa_seat" || p.Name == "meeting_chair"
	}
	for i := range 5000 {
		id := fromPath(fmt.Sprintf("/p/probe_%d.jsonl", i))
		if !takesTrip(id, 0) || isAimlessCycle(id, 0) {
			continue
		}
		tg := resolveWanderTarget(id, 0, s, s.HomeDesks[0], nil)
		if !tg.named || !meeting(tg.piece) {
			continue
		}
		next := (tg.waypoint + 1) % len(s.Waypoints)
		if !s.Waypoints[next].HasGroup || s.Waypoints[next].Group != s.Waypoints[tg.waypoint].Group {
			continue
		}
		var claims spotClaims
		claims.claim(tg.waypoint)
		got := resolveWanderTarget(id, 0, s, s.HomeDesks[0], claims)
		if !got.named || got.waypoint == tg.waypoint || !meeting(got.piece) ||
			s.Waypoints[got.waypoint].Group != s.Waypoints[tg.waypoint].Group {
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
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(sz[0], sz[1]), nil, layout.FloorSeed(floor))
			if !ok {
				continue
			}
			seen := map[[2]layout.Point]bool{}
			for _, desk := range []layout.HomeDesk{s.HomeDesks[0], s.HomeDesks[len(s.HomeDesks)-1]} {
				anchor := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, s.Inner)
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
		{target{named: true, piece: catalogPiece("pantry_counter")}, true},
		{target{named: true, piece: catalogPiece("couch_seat")}, false},
		{target{piece: catalogPiece("pantry_counter")}, false},
	} {
		if got := c.tg.carriesCoffee(); got != c.want {
			t.Errorf("%+v: %v", c.tg, got)
		}
	}
}

// The aimless zones as pickAimlessDest weighed them before the floor carried
// its wander zones (pose/pure.rs:202-215).
const (
	legacyWindowStripH      = 10
	legacyAimlessWindowPct  = 30
	legacyAimlessPantryPct  = 25
	legacyAimlessCorridor   = 20
	legacyAimlessCubiclePct = 15
	legacyAimlessMeetingPct = 10
	legacyAimlessTotalPct   = legacyAimlessWindowPct + legacyAimlessPantryPct + legacyAimlessCorridor +
		legacyAimlessCubiclePct + legacyAimlessMeetingPct
)

// legacyPickAimlessDest is pickAimlessDest as it read the floor's bands and
// rooms itself, frozen as the oracle the zone-reading amble must match.
func legacyPickAimlessDest(s *layout.Scene, seed uint64, desk layout.HomeDesk) layout.Point {
	strip := layout.Bounds{X: s.CubicleBand.X, Y: s.TopMargin + 1, W: s.CubicleBand.W, H: legacyWindowStripH}
	pantry, meeting := strip, strip
	if s.Pantry != nil {
		pantry = s.Pantry.Bounds
	}
	if len(s.MeetingRooms) > 0 {
		meeting = s.MeetingRooms[0].Bounds
	}
	zones := [...]struct {
		b layout.Bounds
		w int
	}{
		{strip, legacyAimlessWindowPct},
		{pantry, legacyAimlessPantryPct},
		{s.Corridor, legacyAimlessCorridor},
		{s.CubicleBand, legacyAimlessCubiclePct},
		{meeting, legacyAimlessMeetingPct},
	}
	roll := low16(seed>>32) % legacyAimlessTotalPct
	zone := zones[len(zones)-1].b
	for _, z := range zones[:len(zones)-1] {
		if roll < z.w {
			zone = z.b
			break
		}
		roll -= z.w
	}
	routable := func(x, y int) bool {
		return s.Walkable.Walkable(x, y) && s.Reachable.Reaches(layout.Point{X: x, Y: y})
	}
	for i := range uint64(aimlessSampleAttempts) {
		h := (seed + i*rng.GoldenGamma) * murmur64aM
		x := zone.X + low16(h)%max(zone.W, 1)
		y := zone.Y + low16(h>>16)%max(zone.H, 1)
		if routable(x, y) {
			return layout.Point{X: x, Y: y}
		}
	}
	c := s.Corridor
	baseX := c.X + low16(seed)%max(c.W, 1)
	midY := c.Y + c.H/2
	inBand := func(x int) bool { return x >= c.X && x < c.X+c.W }
	for d := range c.W {
		if east := baseX + d; inBand(east) && routable(east, midY) {
			return layout.Point{X: east, Y: midY}
		}
		if west := max(baseX-d, 0); inBand(west) && routable(west, midY) {
			return layout.Point{X: west, Y: midY}
		}
	}
	return layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, s.Inner)
}

// contractFloor is a floor layout's contract tests lay out, named by its size
// and number.
type contractFloor struct {
	name string
	s    *layout.Scene
}

// contractFloors are floors 0..4 at each size, in pixels, layout's contract
// tests lay out.
func contractFloors(t *testing.T) []contractFloor {
	t.Helper()
	sizes := [][2]int{{100, 80}, {168, 116}, {226, 150}}
	const floors = 5
	out := make([]contractFloor, 0, len(sizes)*floors)
	for _, size := range sizes {
		for floor := range floors {
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(size[0], size[1]), nil, layout.FloorSeed(floor))
			if !ok {
				t.Fatalf("%dx%d floor %d: no layout", size[0], size[1], floor)
			}
			out = append(out, contractFloor{fmt.Sprintf("%dx%d/floor%d", size[0], size[1], floor), s})
		}
	}
	return out
}

// An amble ends where it did when the walk read the floor's bands and rooms
// itself: on every floor from every desk, and where it falls back to the lane
// (the pocket) or to the desk (the blocked floor).
func TestAnAmbleEndsWhereItDid(t *testing.T) {
	same := func(t *testing.T, s *layout.Scene, desk layout.HomeDesk) {
		t.Helper()
		for id := agent.ID(1); id <= 40; id++ {
			for cycle := range uint64(25) {
				seed := aimlessWanderSeed(id, cycle)
				if got, want := pickAimlessDest(s, seed, desk), legacyPickAimlessDest(s, seed, desk); got != want {
					t.Fatalf("desk %v id %d cycle %d: %v, want %v", desk.At, id, cycle, got, want)
				}
			}
		}
	}
	for _, f := range contractFloors(t) {
		t.Run(f.name, func(t *testing.T) {
			for _, desk := range f.s.HomeDesks {
				same(t, f.s, desk)
			}
		})
	}
	base := l120(t)
	for _, s := range []*layout.Scene{pocketScene(t), blockedScene(base, base.DoorThreshold)} {
		same(t, s, s.HomeDesks[0])
	}
}

// A dwell at a waypoint lies within its piece's window.
func TestADwellIsItsPiecesWindow(t *testing.T) {
	for _, f := range contractFloors(t) {
		for _, w := range f.s.Waypoints {
			lo := uint64(w.Piece.DwellMS[0])
			hi := lo + uint64(w.Piece.DwellMS[1])
			for id := agent.ID(1); id <= 20; id++ {
				if d := dwellMS(w.Piece, id); d < lo || d > hi {
					t.Errorf("%s %s, id %d: dwell %d outside [%d, %d]", f.name, w.Piece.Name, id, d, lo, hi)
				}
			}
		}
	}
}
