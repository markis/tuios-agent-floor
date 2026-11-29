package walk

import (
	"fmt"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// pollStepMS is the test poll beat (walk/tests.rs:157 POLL_STEP_MS).
const pollStepMS = 1000

// fixedLen routes a leg of a fixed octile length: [from, from+(n/20, 0),
// from+(n/10, 0)] (walk/tests.rs:86-103).
type fixedLen struct{ n int }

func (r fixedLen) Route(_ *layout.Mask, from, _, _ layout.Point) []layout.Point {
	return []layout.Point{
		from,
		{X: from.X + r.n/20, Y: from.Y},
		{X: from.X + r.n/10, Y: from.Y},
	}
}

func (fixedLen) NewLayout(layout.Bounds) {}

type routeCall struct{ from, to, aim layout.Point }

// recorder is a straight router remembering every call.
type recorder struct{ calls []routeCall }

func (r *recorder) Route(_ *layout.Mask, from, to, aim layout.Point) []layout.Point {
	r.calls = append(r.calls, routeCall{from, to, aim})
	return []layout.Point{from, to}
}

func (*recorder) NewLayout(layout.Bounds) {}

// idleSlot is walk/tests.rs:109-122 idle_slot: Idle at desk 0 since started.
func idleSlot(path string, started time.Time) *agent.Slot {
	return &agent.Slot{
		ID:             fromPath(path),
		Source:         "claude-code",
		Cwd:            "/p",
		State:          agent.IdleActivity(),
		StateStartedAt: started,
		CreatedAt:      started.Add(-90 * time.Second),
		LastEventAt:    started.Add(-90 * time.Second),
		Desk:           &agent.FloorDesk{},
	}
}

// tripAgent is the first agent of prefix that takes a trip on cycle 0
// (walk/tests.rs:128-133).
func tripAgent(t *testing.T, prefix string) string {
	t.Helper()
	for i := range 500 {
		p := fmt.Sprintf("/p/%s_%d.jsonl", prefix, i)
		if takesTrip(fromPath(p), 0) {
			return p
		}
	}
	t.Fatal("no trip agent")
	return ""
}

// wanderRig is a Floor laid on l120 with one slot.
type wanderRig struct {
	t      *testing.T
	f      *Floor
	s      *layout.Scene
	sl     *agent.Slot
	motion clock.Motion
}

func newRig(t *testing.T, sl *agent.Slot, r route.Router, m clock.Motion) *wanderRig {
	t.Helper()
	s := l120(t)
	f := NewFloor(r)
	f.Step(s, sceneOf(), t0, m)
	return &wanderRig{t: t, f: f, s: s, sl: sl, motion: m}
}

func (r *wanderRig) advance(now time.Time) wanderFrame {
	return r.f.advanceWander(r.sl, now, r.s, r.s.HomeDesks[0], planner{r.f.router, r.motion})
}

func (r *wanderRig) wander() *wanderState { return &r.f.walks[r.sl.ID].wander }

// untilLeaves advances every poll beat from now until the phase is not from,
// failing past timeoutMS; it returns that instant and frame.
func (r *wanderRig) untilLeaves(now time.Time, from phase, timeoutMS int) (time.Time, wanderFrame) {
	r.t.Helper()
	for elapsed := 0; elapsed <= timeoutMS; elapsed += pollStepMS {
		at := now.Add(time.Duration(elapsed) * time.Millisecond)
		if fr := r.advance(at); fr.phase != from {
			return at, fr
		}
	}
	r.t.Fatalf("still phase %d after %d ms", from, timeoutMS)
	return now, wanderFrame{}
}

// cycle drives a trip agent to its waypoint: out at the returned instant.
func (r *wanderRig) walkOut() time.Time {
	r.t.Helper()
	r.advance(t0)
	at, fr := r.untilLeaves(t0, phaseSeated, 60_000)
	if fr.phase != phaseOut {
		r.t.Fatalf("phase %d, want out", fr.phase)
	}
	return at
}

// walk/tests.rs:7 walk_state_default_fields.
func TestAFreshWanderIsSeatedAndNeverAdvanced(t *testing.T) {
	w := state{}.wander
	if w.cycle != 0 || w.phase != phaseSeated || !w.phaseStartedAt.IsZero() || !w.lastAdvancedAt.IsZero() || w.target.named {
		t.Fatalf("%+v", w)
	}
}

// walk/tests.rs:242 fresh_idle_inits_to_seated_phase.
func TestAFreshIdleAgentStartsSeated(t *testing.T) {
	r := newRig(t, idleSlot("/p/a.jsonl", t0), stub(), clock.Full)
	if fr := r.advance(t0); fr.phase != phaseSeated || r.wander().cycle != 0 {
		t.Fatalf("%+v cycle %d", fr, r.wander().cycle)
	}
}

// walk/tests.rs:259 seated_transitions_to_walking_out_on_trip_cycle.
func TestATripCycleWalksOut(t *testing.T) {
	r := newRig(t, idleSlot(tripAgent(t, "trip"), t0), stub(), clock.Full)
	r.walkOut()
}

// walk/tests.rs:281 non_trip_cycle_stays_seated.
func TestANonTripCycleStaysSeated(t *testing.T) {
	var path string
	for i := range 500 {
		p := fmt.Sprintf("/p/stay_%d.jsonl", i)
		if !takesTrip(fromPath(p), 0) {
			path = p
			break
		}
	}
	sl := idleSlot(path, t0)
	r := newRig(t, sl, stub(), clock.Full)
	for ms := 0; ms <= int(seatedDwellMS(worldtest.Office().Pack, sl.ID))+1000; ms += pollStepMS {
		if fr := r.advance(at(int64(ms))); fr.phase != phaseSeated {
			t.Fatalf("phase %d at %d", fr.phase, ms)
		}
	}
}

// tripTour walks sl's agent through out, there, back and seated.
func tripTour(t *testing.T, prefix string, rt route.Router) (*wanderRig, time.Time) {
	t.Helper()
	r := newRig(t, idleSlot(tripAgent(t, prefix), t0), rt, clock.Full)
	out := r.walkOut()
	return r, out
}

// walk/tests.rs:309 walking_out_transitions_to_at_waypoint_on_arrival.
func TestAWalkOutArrivesAtTheWaypoint(t *testing.T) {
	r, out := tripTour(t, "wp", fixedLen{200})
	r.untilLeaves(out, phaseOut, 60_000)
	if r.wander().phase != phaseThere {
		t.Fatalf("phase %d", r.wander().phase)
	}
}

// walk/tests.rs:342 at_waypoint_transitions_to_walking_back_after_dwell.
func TestTheDwellEndsInTheWalkBack(t *testing.T) {
	r, out := tripTour(t, "dwell", fixedLen{200})
	there, _ := r.untilLeaves(out, phaseOut, 60_000)
	_, fr := r.untilLeaves(there, phaseThere, 20_000+60_000)
	if fr.phase != phaseBack {
		t.Fatalf("phase %d", fr.phase)
	}
}

// walk/tests.rs:376 walking_back_arrival_increments_cycle_n_and_resets_to_seated.
func TestTheWalkBackSitsDownAndCountsTheCycle(t *testing.T) {
	r, out := tripTour(t, "cyc", fixedLen{200})
	there, _ := r.untilLeaves(out, phaseOut, 60_000)
	back, _ := r.untilLeaves(there, phaseThere, 80_000)
	_, fr := r.untilLeaves(back, phaseBack, 60_000)
	if fr.phase != phaseSeated || r.wander().cycle != 1 {
		t.Fatalf("phase %d cycle %d", fr.phase, r.wander().cycle)
	}
}

// walk/tests.rs:408 dwell_time_independent_of_path_length.
func TestTheDwellIsIndependentOfThePathLength(t *testing.T) {
	path := tripAgent(t, "dwell2")
	dwell := func(n int) time.Duration {
		r := newRig(t, idleSlot(path, t0), fixedLen{n}, clock.Full)
		out := r.walkOut()
		there, _ := r.untilLeaves(out, phaseOut, 120_000)
		left, _ := r.untilLeaves(there, phaseThere, 120_000)
		return left.Sub(there)
	}
	a, b := dwell(150), dwell(800)
	if d := a - b; d > time.Second || d < -time.Second {
		t.Fatalf("dwell %v vs %v", a, b)
	}
}

// walk/tests.rs:516 arrival_pause_holds_walking_out_phase.
func TestTheArrivalPauseHoldsTheWalkOut(t *testing.T) {
	r, _ := tripTour(t, "pause", fixedLen{200})
	w := r.wander()
	if w.profile.PauseMS < 2 {
		t.Fatalf("pause %d", w.profile.PauseMS)
	}
	now := w.phaseStartedAt.Add(millis(w.profile.DurationMS + w.profile.PauseMS/2))
	if fr := r.advance(now); fr.phase != phaseOut {
		t.Fatalf("phase %d", fr.phase)
	}
}

// walk/tests.rs:561 idempotent_same_now_does_not_mutate_state.
func TestARepeatAtTheSameNowChangesNothing(t *testing.T) {
	r, out := tripTour(t, "idem", stub())
	before := *r.wander()
	if fr := r.advance(out); fr.phase != phaseOut {
		t.Fatalf("phase %d", fr.phase)
	}
	if *r.wander() != before {
		t.Fatalf("changed: %+v -> %+v", before, *r.wander())
	}
}

// walk/tests.rs:593 bootstrap_fast_forwards_cycle_n.
func TestTheBootstrapFastForwardsTheCycle(t *testing.T) {
	sl := idleSlot("/p/bootstrap.jsonl", t0)
	sl.StateStartedAt = t0.Add(-time.Duration(10*estWanderCycleMS(worldtest.Office().Pack, sl.ID)) * time.Millisecond)
	r := newRig(t, sl, stub(), clock.Full)
	r.advance(t0)
	if c := r.wander().cycle; c != 10 {
		t.Fatalf("cycle %d", c)
	}
}

// walk/tests.rs:614 stale_resume_resyncs_without_replay.
func TestAStaleResumeResyncsWithoutReplay(t *testing.T) {
	r, t1 := tripTour(t, "stale", stub())
	est := estWanderCycleMS(worldtest.Office().Pack, r.sl.ID)
	if 20*est <= staleResumeGapMS(r.sl.ID) {
		t.Fatal("gap not stale")
	}
	fr := r.advance(t1.Add(millis(20 * est)))
	if fr.phase != phaseSeated || r.wander().cycle < 18 {
		t.Fatalf("phase %d cycle %d", fr.phase, r.wander().cycle)
	}
}

// walk/tests.rs:653 long_dwell_never_trips_stale_resume_on_screen.
func TestALongDwellNeverTripsTheStaleResume(t *testing.T) {
	r, out := tripTour(t, "longdwell", fixedLen{200})
	t2, _ := r.untilLeaves(out, phaseOut, 60_000)
	w := r.wander()
	end := w.phaseStartedAt.Add(millis(wanderDwellEstMS)).Add(-2 * time.Second)
	if w.target.named {
		end = w.phaseStartedAt.Add(millis(dwellMS(w.target.piece, r.sl.ID))).Add(-2 * time.Second)
	}
	for now := t2.Add(paintFrame); now.Before(end); now = now.Add(paintFrame) {
		if fr := r.advance(now); fr.phase != phaseThere {
			t.Fatalf("phase %d at %v", fr.phase, now.Sub(t2))
		}
	}
}

// walk/tests.rs:711 wander_out_profile_aims_at_the_jittered_goal_the_render_uses.
func TestTheWalkOutAimsAtTheJitteredGoal(t *testing.T) {
	var path string
	for i := range 2000 {
		p := fmt.Sprintf("/p/jout_%d.jsonl", i)
		id := fromPath(p)
		if takesTrip(id, 0) && jitterAim(id, layout.Point{X: 50, Y: 50}) != (layout.Point{X: 50, Y: 50}) {
			path = p
			break
		}
	}
	rec := &recorder{}
	sl := idleSlot(path, t0)
	r := newRig(t, sl, rec, clock.Full)
	r.walkOut()
	last := rec.calls[len(rec.calls)-1]
	dest := r.wander().target.dest
	if last.to != dest || last.aim != jitterAim(sl.ID, dest) {
		t.Fatalf("last call %+v, dest %v", last, dest)
	}
}

// walk/tests.rs:740 back_profile_aims_at_the_jittered_desk_goal_the_render_uses.
func TestTheBackProfileAimsAtTheJitteredDeskGoal(t *testing.T) {
	var id agent.ID
	for i := range 2000 {
		id = fromPath(fmt.Sprintf("/p/jback_%d.jsonl", i))
		if jitterAim(id, layout.Point{X: 50, Y: 50}) != (layout.Point{X: 50, Y: 50}) {
			break
		}
	}
	s := l120(t)
	rec := &recorder{}
	desk := s.HomeDesks[0]
	planner{rec, clock.Full}.backProfile(s, id, desk, target{dest: layout.Point{X: 40, Y: 60}})
	approach, _ := deskLegEndpoint(desk, s)
	want := routeCall{layout.Point{X: 40, Y: 60}, approach, jitterAim(id, approach)}
	if len(rec.calls) != 1 || rec.calls[0] != want {
		t.Fatalf("calls %+v, want %+v", rec.calls, want)
	}
}

// walk/tests.rs:771 wander_dest_for_pantry_is_the_home_desk_stand_point.
func TestThePantryDestIsTheHomeDesksApproachPoint(t *testing.T) {
	s := l120(t)
	pi := pantryIndex(s)
	if pi < 0 {
		t.Fatal("no pantry")
	}
	var path string
	for i := range 8000 {
		p := fmt.Sprintf("/p/mirror_%d.jsonl", i)
		id := fromPath(p)
		if takesTrip(id, 0) && !isAimlessCycle(id, 0) && waypointIndexForCycle(id, 0, len(s.Waypoints)) == pi {
			path = p
			break
		}
	}
	if path == "" {
		t.Fatal("no agent")
	}
	r := newRig(t, idleSlot(path, t0), stub(), clock.Full)
	r.advance(t0)
	_, fr := r.untilLeaves(t0, phaseSeated, 120_000)
	wp := s.Waypoints[pi]
	want := s.Approach(&wp, s.HomeDesks[0].At)
	// 120 wide, the pantry stands the compact counter.
	if !fr.target.named || fr.target.piece.Name != "pantry_counter_small" || fr.target.seat != nil || fr.target.dest != want {
		t.Fatalf("%+v, want dest %v", fr.target, want)
	}
}

// outOn puts id's wander at phase on waypoint wp, at the catalog piece called
// piece.
func (f *Floor) outOn(id agent.ID, ph phase, wp int, piece string) {
	f.walks[id] = &state{wander: wanderState{phase: ph, target: target{named: true, waypoint: wp, piece: catalogPiece(piece)}}}
}

// walk/tests.rs:908 spot_claims_holds_only_exclusive_spots_of_other_agents_out_on_a_trip.
func TestSpotClaimsHoldOnlyOthersExclusiveSpots(t *testing.T) {
	f := NewFloor(stub())
	me := fromPath("/p/claims-me.jsonl")
	f.outOn(me, phaseThere, 5, "couch_seat")
	f.outOn(fromPath("/p/claims-me.jsonl-sitter"), phaseThere, 3, "meeting_chair")
	f.outOn(fromPath("/p/claims-me.jsonl-caller"), phaseThere, 9, "phone_booth")
	f.outOn(fromPath("/p/claims-me.jsonl-stander"), phaseThere, 7, "printer")
	c := f.spotClaims(me)
	if !c.holds(3) || !c.holds(9) || c.holds(7) || c.holds(5) {
		t.Fatalf("claims %v", c)
	}
}

// walk/tests.rs:936 spot_claims_ignores_a_seated_agents_stale_target.
func TestSpotClaimsIgnoreASeatedAgentsStaleTarget(t *testing.T) {
	f := NewFloor(stub())
	f.outOn(fromPath("/p/claims-resumed.jsonl"), phaseSeated, 3, "meeting_chair")
	if c := f.spotClaims(fromPath("/p/claims-me.jsonl")); c.holds(3) {
		t.Fatalf("claims %v", c)
	}
}

// design Decision 3: a zero state start is fresh.
func TestAZeroStateStartIsFresh(t *testing.T) {
	r := newRig(t, idleSlot("/p/zero.jsonl", time.Time{}), stub(), clock.Full)
	for _, now := range []time.Time{t0, t0.Add(time.Second)} {
		if fr := r.advance(now); fr.phase != phaseSeated {
			t.Fatalf("phase %d", fr.phase)
		}
	}
	if !r.wander().phaseStartedAt.Equal(t0) {
		t.Fatalf("phaseStartedAt %v", r.wander().phaseStartedAt)
	}
}

// anim.rs:86-89, walk/mod.rs:335-342: under Still no trip sets off.
func TestUnderStillNoTripSetsOff(t *testing.T) {
	r := newRig(t, idleSlot(tripAgent(t, "still"), t0), stub(), clock.Still)
	for ms := 0; ms <= 60_000; ms += pollStepMS {
		if fr := r.advance(at(int64(ms))); fr.phase != phaseSeated {
			t.Fatalf("phase %d at %d", fr.phase, ms)
		}
	}
	if r.wander().cycle < 1 {
		t.Fatal("cycle never counted")
	}
}

func TestAFloorWithoutWaypointsKeepsEveryoneSeated(t *testing.T) {
	r := newRig(t, idleSlot(tripAgent(t, "nowp"), t0), stub(), clock.Full)
	s := *r.s
	s.Waypoints = nil
	r.s = &s
	var fr wanderFrame
	for ms := uint64(0); ms <= seatedDwellMS(worldtest.Office().Pack, r.sl.ID)+1000; ms += pollStepMS {
		fr = r.advance(t0.Add(millis(ms)))
	}
	if fr.phase != phaseSeated || r.wander().cycle != 1 {
		t.Fatalf("phase %d cycle %d", fr.phase, r.wander().cycle)
	}
}

// Review Focus 5: a backward clock holds the wander.
func TestABackwardClockHoldsTheWander(t *testing.T) {
	r, t1 := tripTour(t, "back", stub())
	before := *r.wander()
	if fr := r.advance(t1.Add(-5 * time.Second)); fr.phase != phaseOut {
		t.Fatalf("phase %d", fr.phase)
	}
	if got := *r.wander(); got != before || !got.lastAdvancedAt.Equal(t1) {
		t.Fatalf("changed: %+v -> %+v", before, got)
	}
}
