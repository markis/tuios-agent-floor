package walk

import (
	"slices"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/rng"
)

const (
	// staleResumeGapBaseMS and staleResumeGapRangeMS are pose/pure.rs:21 and :23.
	staleResumeGapBaseMS  = 7_000
	staleResumeGapRangeMS = 6_000
	// wanderWalkEstMS is pose/pure.rs:27, one walk leg of the cycle estimate.
	wanderWalkEstMS = 3_500
	// wanderDwellEstMS is pose/pure.rs:29, also the aimless dwell (walk/mod.rs:330).
	wanderDwellEstMS = 18_000
	// tripChanceSpanPct and aimlessPrefSpanPct are pose/pure.rs:110-111.
	tripChanceSpanPct  = 36
	aimlessPrefSpanPct = 51
	// aimlessSampleAttempts is pose/pure.rs:234's sample count.
	aimlessSampleAttempts = 32

	// phi3Gamma is pose/pure.rs:72, floor(2^64/phi3), phi3 the real root of
	// x^4 = x + 1.
	phi3Gamma uint64 = 0xd1b54a32d192ed03
	// murmur64aM is lib.rs:123.
	murmur64aM uint64 = 0xc6a4a7935bd1e995
	// splitmix64M1 is core id.rs:23.
	splitmix64M1 uint64 = 0xbf58476d1ce4e5b9

	// The aimless zones (pose/pure.rs:202-215).
	windowStripH      = 10
	aimlessWindowPct  = 30
	aimlessPantryPct  = 25
	aimlessCorridor   = 20
	aimlessCubiclePct = 15
	aimlessMeetingPct = 10
	aimlessTotalPct   = aimlessWindowPct + aimlessPantryPct + aimlessCorridor + aimlessCubiclePct + aimlessMeetingPct
)

// low16 keeps x's low 16 bits, as the reference's `as u16` casts do (notes §14).
func low16(x uint64) int { return int(x & 0xffff) }

// staleResumeGapMS is the per-agent gap above which a floor re-bootstraps
// (pose/pure.rs:67-69 stale_resume_gap_ms).
func staleResumeGapMS(id agent.ID) uint64 {
	return staleResumeGapBaseMS + (uint64(id)>>16)%staleResumeGapRangeMS
}

// jitteredDwell is the window's base plus a per-agent jitter within its range
// (pose/pure.rs:77-80 jittered_dwell).
func jitteredDwell(w layout.DwellWindow, id agent.ID, tag uint64) uint64 {
	return uint64(w.BaseMS) + rng.SplitMix64(uint64(id)^tag)%uint64(max(w.RangeMS, 1)) //nolint:gosec // windows are positive
}

// dwellMS is how long an agent lingers at a waypoint of kind (pose/pure.rs:85-87
// dwell_ms).
func dwellMS(kind layout.WaypointKind, id agent.ID) uint64 {
	return jitteredDwell(layout.Def(kind.Kind()).Dwell, id, phi3Gamma)
}

// seatedDwellMS is how long an agent sits at its desk between trips
// (pose/pure.rs:90-92 seated_dwell_ms).
func seatedDwellMS(id agent.ID) uint64 {
	return jitteredDwell(layout.DeskFurnitureDef().Dwell, id, rng.GoldenGamma)
}

// estWanderCycleMS is the estimated wall time of a whole wander cycle
// (pose/pure.rs:96-98 est_wander_cycle_ms).
func estWanderCycleMS(id agent.ID) uint64 {
	return seatedDwellMS(id) + 2*wanderWalkEstMS + wanderDwellEstMS
}

// personality is an agent's wander habits, hashed from its id
// (pose/pure.rs:100-108 Personality).
type personality struct{ tripChancePct, aimlessPrefPct uint8 }

// personalityFor is pose/pure.rs:114-120 personality_for.
func personalityFor(id agent.ID) personality {
	h := uint64(id)
	return personality{
		tripChancePct:  uint8(25 + h%tripChanceSpanPct),
		aimlessPrefPct: uint8((h >> 8) % aimlessPrefSpanPct),
	}
}

// takesTrip is whether id walks out on cycle (pose/pure.rs:124-128 takes_trip).
func takesTrip(id agent.ID, cycle uint64) bool {
	mix := uint64(id) ^ cycle*rng.GoldenGamma
	return mix%100 < uint64(personalityFor(id).tripChancePct)
}

// isAimlessCycle is whether a trip ambles rather than visits a waypoint
// (pose/pure.rs:132-136 is_aimless_cycle).
func isAimlessCycle(id agent.ID, cycle uint64) bool {
	mix := uint64(id) ^ cycle*splitmix64M1
	return mix%100 < uint64(personalityFor(id).aimlessPrefPct)
}

// waypointIndexForCycle is the waypoint cycle first tries (pose/pure.rs:144-146).
func waypointIndexForCycle(id agent.ID, cycle uint64, n int) int {
	return rng.Spread(uint64(id)^cycle, n)
}

// aimlessWanderSeed is pose/pure.rs:192-194 aimless_wander_seed.
func aimlessWanderSeed(id agent.ID, cycle uint64) uint64 {
	return uint64(id) ^ cycle*phi3Gamma
}

// pickAimlessDest is a routable pixel to amble to, never one inside furniture
// (pose/pure.rs:201-268 pick_aimless_dest).
func pickAimlessDest(s *layout.Scene, seed uint64, desk layout.HomeDesk) layout.Point {
	strip := layout.Bounds{X: s.CubicleBand.X, Y: s.TopMargin + 1, W: s.CubicleBand.W, H: windowStripH}
	pantry, meeting := strip, strip
	if s.Pantry != nil {
		pantry = s.Pantry.Bounds
	}
	if b, ok := s.MeetingRoomBounds(0); ok {
		meeting = b
	}
	zones := [...]struct {
		b layout.Bounds
		w int
	}{
		{strip, aimlessWindowPct},
		{pantry, aimlessPantryPct},
		{s.Corridor, aimlessCorridor},
		{s.CubicleBand, aimlessCubiclePct},
		{meeting, aimlessMeetingPct},
	}
	roll := low16(seed>>32) % aimlessTotalPct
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
	return layout.DeskWalkAnchorFacing(desk.At, desk.Facing, s.Inner)
}

// target is where a wander goes: a named waypoint (an index into s.Waypoints,
// its kind, the seat foot cell it settles onto, nil to stand at dest) or an
// aimless amble to dest.
type target struct {
	dest     layout.Point
	named    bool
	waypoint int
	kind     layout.WaypointKind
	seat     *layout.Point
}

// carriesCoffee is whether the walk holds a coffee (walk/mod.rs:111-119).
func (t target) carriesCoffee() bool { return t.named && t.kind == layout.PantryWaypoint }

// spotClaims are the exclusive waypoints already spoken for, by index
// (pose/pure.rs:276-293 SpotClaims).
type spotClaims []int

// claim records wp, idempotently.
func (c *spotClaims) claim(wp int) {
	if !c.holds(wp) {
		*c = append(*c, wp)
	}
}

// holds is whether wp is claimed.
func (c spotClaims) holds(wp int) bool { return slices.Contains(c, wp) }

// resolveWanderTarget is where id wanders on cycle, origin being the desk that
// breaks approach-side ties (pose/pure.rs:302-347 resolve_wander_target).
func resolveWanderTarget(id agent.ID, cycle uint64, s *layout.Scene, origin layout.HomeDesk, claimed spotClaims) target {
	amble := func() target {
		return target{dest: pickAimlessDest(s, aimlessWanderSeed(id, cycle), origin)}
	}
	if isAimlessCycle(id, cycle) {
		return amble()
	}
	n := len(s.Waypoints)
	first := waypointIndexForCycle(id, cycle, n)
	idx := -1
	for step := range n {
		if i := (first + step) % n; !claimed.holds(i) {
			idx = i
			break
		}
	}
	if idx < 0 {
		return amble()
	}
	wp := s.Waypoints[idx]
	dest := s.ApproachPoint(wp.Kind.Kind(), wp.Pos, origin.At, wp.Facing)
	if dest == wp.Pos {
		return amble()
	}
	t := target{dest: dest, named: true, waypoint: idx, kind: wp.Kind}
	if cell, ok := layout.SeatedFootCell(wp.Kind.Kind(), wp.Pos, s.Inner); ok {
		t.seat = &cell
	}
	return t
}
