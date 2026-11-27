// Package walk plans and times the office's walks: the legs between a desk, the
// door and the rest of the floor.
package walk

import (
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/physics"
	"tuios-office/internal/scene/route"
)

const (
	// entryAnimationMS is the entry window: the walk is armed only while the
	// slot arrived less than this long ago (pose/pure.rs:52-61
	// ENTRY_ANIMATION_MS).
	entryAnimationMS = 4000
	// exitBudgetMarginMS is shaved off agent.ExitGrace so the compressed exit
	// walk reaches the door before the slot is reaped (pose/mod.rs:133-135
	// EXIT_BUDGET_MARGIN_MS).
	exitBudgetMarginMS = 300
)

// jitter constants (pose/mod.rs:678-679 JITTER_MAX_PX, JITTER_SPAN) and the
// y hash shift (pose/mod.rs:686 Y_HASH_SHIFT).
const (
	jitterMaxPx = 4
	jitterSpan  = 2*jitterMaxPx + 1
	yHashShift  = 16
)

// settle is the glide on and off a seat the router never plans: start is the
// seat to rise off (prepended), end the seat to settle onto (appended)
// (walk/mod.rs:496-528 Settle).
type settle struct{ start, end *layout.Point }

// legPlan is one walk leg to freeze a profile for (walk/mod.rs:532-538 LegPlan).
type legPlan struct {
	from, to layout.Point
	settle   settle
	intent   physics.Intent
}

// planner is what a frame plans its walk legs with (walk/mod.rs Planner).
type planner struct {
	router route.Router
	motion clock.Motion
}

// timed is prof for a walk set off now: the zero (instant) Profile under Still
// (walk/mod.rs timed, anim.rs:84 motions_take_time).
func (p planner) timed(prof physics.Profile) physics.Profile {
	if p.motion == clock.Still {
		return physics.Profile{}
	}
	return prof
}

// snapshotLegProfile freezes the timing profile of a leg set off now
// (walk/mod.rs:562-568 snapshot_leg_profile).
func (p planner) snapshotLegProfile(m *layout.Mask, id agent.ID, leg legPlan) physics.Profile {
	return p.timed(p.routedProfile(m, id, leg))
}

// routedProfile is leg's profile as a walk that takes time, the untimed half of
// snapshotLegProfile (walk/mod.rs:572-583 routed_profile). It measures the
// ROUTED polyline, or the duration ends before the sprite arrives and it pops.
func (p planner) routedProfile(m *layout.Mask, id agent.ID, leg legPlan) physics.Profile {
	path := routeJittered(p.router, m, id, leg.from, leg.to)
	return physics.WalkProfile(measuredLegLen(path, leg.settle), leg.intent, id)
}

// settleLen is the octile length of the settle segment approach to seat, 0
// without a seat (walk/mod.rs:611-613 settle_len).
func settleLen(approach layout.Point, seat *layout.Point) uint32 {
	if seat == nil {
		return 0
	}
	return physics.OctileDistance(approach, *seat)
}

// measuredLegLen is the rendered length of a leg: the routed polyline plus its
// settles, at least 1 (walk/mod.rs:618-622 measured_leg_len).
func measuredLegLen(rt []layout.Point, s settle) uint32 {
	var start, end uint32
	if len(rt) > 0 {
		start = settleLen(rt[0], s.start)
		end = settleLen(rt[len(rt)-1], s.end)
	}
	return max(physics.OctilePathLen(rt)+start+end, 1)
}

// jitterAim is the per-agent routing aim, hashed from the id so converging
// agents take different polylines; saturating at 0 (pose/mod.rs:686-695
// jitter_aim).
func jitterAim(id agent.ID, p layout.Point) layout.Point {
	h := uint64(id)
	jx := int(h%jitterSpan) - jitterMaxPx
	jy := int((h>>yHashShift)%jitterSpan) - jitterMaxPx
	return layout.Point{X: max(p.X+jx, 0), Y: max(p.Y+jy, 0)}
}

// routeJittered routes the leg aimed at the jittered goal; every leg goes
// through it so the shape, the measured length and the cache key agree
// (pose/mod.rs:700-708 route_jittered).
func routeJittered(r route.Router, m *layout.Mask, id agent.ID, from, to layout.Point) []layout.Point {
	return r.Route(m, from, to, jitterAim(id, to))
}

// deskApproachCell is the reachable cell on an allowed side of the desk an
// arrival routes to; false when the chair itself is the "no approach" sentinel
// (pose/mod.rs:147-157 desk_approach_cell).
func deskApproachCell(desk layout.HomeDesk, s *layout.Scene) (layout.Point, bool) {
	chair := layout.DeskWalkAnchorFacing(desk.At, desk.Facing, s.Inner)
	cell := s.ApproachPoint(layout.Desk, chair, chair, desk.Facing)
	return cell, cell != chair
}

// deskLegEndpoint is the routing endpoint of a desk-bound leg and the chair to
// settle on or off, or (chair, nil) when the desk is boxed in
// (pose/mod.rs:168-174 desk_leg_endpoint).
//
//nolint:gocritic // nonamedreturns forbids naming the pair
func deskLegEndpoint(desk layout.HomeDesk, s *layout.Scene) (layout.Point, *layout.Point) {
	chair := layout.DeskWalkAnchorFacing(desk.At, desk.Facing, s.Inner)
	if cell, ok := deskApproachCell(desk, s); ok {
		return cell, &chair
	}
	return chair, nil
}

// exitElapsedMS is the time-compressed elapsed of an exit leg, so the walk
// reaches the door before the slot is reaped (pose/mod.rs:209-225
// exit_elapsed_ms).
func exitElapsedMS(p *physics.Profile, elapsed uint64) uint64 {
	budget := uint64(max(agent.ExitGrace.Milliseconds()-exitBudgetMarginMS, 0))
	if p.DurationMS+p.PauseMS <= budget {
		return elapsed
	}
	return max(mulDivSat(elapsed, p.DurationMS, max(budget, 1)), elapsed)
}

// mulDivSat is a*b/c with the product saturating at MaxUint64, as the
// reference's saturating_mul then divide.
func mulDivSat(a, b, c uint64) uint64 {
	if a != 0 && b > ^uint64(0)/a {
		return ^uint64(0) / c
	}
	return a * b / c
}

// arriving is sl's arrival while now is inside its entry window
// (pose/pure.rs:52-61 arriving).
func arriving(sl *agent.Slot, now time.Time) (time.Time, bool) {
	if sl.ArrivedAt == nil || elapsedMS(now, *sl.ArrivedAt) >= entryAnimationMS {
		return time.Time{}, false
	}
	return *sl.ArrivedAt, true
}

// elapsedMS is the whole milliseconds from since to now, 0 when since is later
// (anim.rs elapsed_ms).
func elapsedMS(now, since time.Time) uint64 {
	if ms := now.Sub(since).Milliseconds(); ms > 0 {
		return uint64(ms)
	}
	return 0
}
