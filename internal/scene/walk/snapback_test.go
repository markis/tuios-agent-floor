package walk

import (
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// workingAt is part A's runningSlot(arrived) with StateStartedAt = started.
func workingAt(started, arrived time.Time) *agent.Slot {
	sl := runningSlot(arrived)
	sl.StateStartedAt = started
	return sl
}

// laid is a Floor routing with r after one Step of an empty scene on s, so a
// test can set f.history before stepping.
func laid(s *layout.Scene, r route.Router) *Floor {
	f := NewFloor(r)
	f.Step(s, agent.UniformScene(200), t0, clock.Full)
	return f
}

func plus(p layout.Point, dx, dy int) layout.Point { return layout.Point{X: p.X + dx, Y: p.Y + dy} }

func chairOf(l *layout.Scene, i int) layout.Point {
	return layout.DeskWalkAnchorFacing(worldtest.Office().Pack, l.HomeDesks[i].At, l.HomeDesks[i].Facing, l.Inner)
}

// pose/tests.rs:110 a snap-back from a seat starts at the seat.
func TestASnapBackFromASeatStartsAtTheSeat(t *testing.T) {
	l := l120(t)
	d := l.HomeDesks[0]
	seat, approach := plus(d.At, 50, 30), plus(d.At, 56, 30)
	f := laid(l, stub())
	f.walks[snapID] = &state{wander: wanderState{
		phase:          phaseThere,
		profile:        physics.WalkProfile(100, physics.WanderBack, snapID),
		phaseStartedAt: t0,
		lastAdvancedAt: t0,
		target:         target{dest: approach, named: true, waypoint: 0, piece: catalogPiece("couch_seat"), seat: &seat},
	}}
	if p := f.Step(l, sceneOf(entrySlot(at(-60_000))), t0, clock.Full).Poses[snapID]; p.Walking || p.Rest != AtWaypoint {
		t.Fatalf("the resting pose is %+v", p)
	}
	p := f.Step(l, sceneOf(workingAt(t0, at(-60_000))), at(50), clock.Full).Poses[snapID]
	if !p.Walking || p.Segment.From() != seat {
		t.Fatalf("snap-back %+v, seat %v", p, seat)
	}
}

// pose/tests.rs:163 the snap-back origin is frozen.
func TestTheSnapBackOriginIsFrozen(t *testing.T) {
	l := l120(t)
	from := plus(l.HomeDesks[0].At, 50, 30)
	f := laid(l, stub())
	f.history[snapID] = from
	as := sceneOf(workingAt(t0, at(-60_000)))
	for i := range 8 {
		p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[snapID]
		if !p.Walking || p.Segment.From() != from {
			t.Fatalf("frame %d: %+v", i, p)
		}
	}
}

// pose/tests.rs:204 a seated draw forgets the waypoint.
func TestASeatedDrawForgetsTheWaypoint(t *testing.T) {
	l := l120(t)
	hist := plus(l.HomeDesks[0].At, 16, 12)
	f := laid(l, stub())
	f.history[snapID] = hist
	started := t0.Add(time.Second)
	if p := f.Step(l, sceneOf(workingAt(started, at(-60_000))), started.Add(900*time.Millisecond+paintFrame), clock.Full).
		Poses[snapID]; p != (Pose{}) {
		t.Fatalf("past the window: %+v", p)
	}
	ra := workingAt(started.Add(time.Second), at(-60_000))
	ra.State = agent.RequiresActionActivity(nil)
	if p := f.Step(l, sceneOf(ra), ra.StateStartedAt, clock.Full).Poses[snapID]; p.Walking {
		t.Fatalf("a seated draw left a history: %+v", p)
	}
	idle := idleAt(snapID, 0, started, 60*time.Second)
	f.history[snapID] = hist
	if p := f.Step(l, sceneOf(idle), at(2000), clock.Full).Poses[snapID]; p != (Pose{}) {
		t.Fatalf("idle %+v", p)
	}
	exiting := at(3000)
	idle.ExitingAt = &exiting
	if p := f.Step(l, sceneOf(idle), exiting, clock.Full).Poses[snapID]; p.Walking && p.Segment.From() == hist {
		t.Fatalf("the exit walks from the forgotten %v", hist)
	}
}

// pose/tests.rs:254 a repeat step at the same now changes no snap-back.
func TestARepeatStepAtTheSameNowChangesNoSnapBack(t *testing.T) {
	l := l120(t)
	f := laid(l, stub())
	f.history[snapID] = plus(l.HomeDesks[0].At, 16, 12)
	as := sceneOf(workingAt(t0, at(-60_000)))
	seated := false
	for i := range 60 {
		now := t0.Add(time.Duration(i) * paintFrame)
		first := f.Step(l, as, now, clock.Full).Poses[snapID]
		h, hok := f.history[snapID]
		for range 3 {
			p := f.Step(l, as, now, clock.Full).Poses[snapID]
			if h2, ok := f.history[snapID]; p != first || h2 != h || ok != hok {
				t.Fatalf("frame %d: %+v then %+v", i, first, p)
			}
		}
		seated = seated || first == (Pose{})
	}
	if !seated {
		t.Fatal("never seated")
	}
}

// pose/tests.rs:330 a long snap-back walks past its window.
func TestALongSnapBackWalksPastItsWindow(t *testing.T) {
	l := l120(t)
	f := laid(l, stub())
	f.history[snapID] = plus(l.HomeDesks[0].At, 50, 30)
	as := sceneOf(workingAt(t0, at(-60_000)))
	past, seated := false, false
	for i := range 90 {
		now := t0.Add(time.Duration(i) * paintFrame)
		p := f.Step(l, as, now, clock.Full).Poses[snapID]
		past = past || (p.Walking && now.Sub(t0) > snapBackMS*time.Millisecond)
		if p == (Pose{}) {
			seated = true
		} else if seated {
			t.Fatalf("frame %d walks again", i)
		}
	}
	if !past || !seated {
		t.Fatalf("walked past the window %v, seated after %v", past, seated)
	}
}

// pose/tests.rs:369 a snap-back comes in by the approach cell.
func TestASnapBackComesInByTheApproachCell(t *testing.T) {
	l := l120(t)
	idx, approach := -1, layout.Point{}
	for i, d := range l.HomeDesks {
		if cell, ok := deskApproachCell(d, l); ok {
			idx, approach = i, cell
			break
		}
	}
	if idx < 0 {
		t.Fatal("no desk with an approach cell")
	}
	id := fromPath("/snapapproach/slot.jsonl")
	chair := chairOf(l, idx)
	f := laid(l, stub())
	f.history[id] = plus(chair, 40, 25)
	sl := workingAt(t0, at(-60_000))
	sl.ID, sl.Desk = id, &agent.FloorDesk{Index: idx}
	if p := f.Step(l, sceneOf(sl), t0, clock.Full).Poses[id]; !p.Walking {
		t.Fatalf("pose %+v", p)
	}
	path := f.walks[id].path
	if n := len(path); n < 2 || path[n-1] != chair || path[n-2] != approach {
		t.Fatalf("path %v, approach %v, chair %v", path, approach, chair)
	}
}

// pose/tests.rs:415 no snap-back from beside the chair.
func TestNoSnapBackFromBesideTheChair(t *testing.T) {
	l := l120(t)
	chair := chairOf(l, 0)
	f := laid(l, stub())
	f.history[snapID] = layout.Point{X: chair.X, Y: chair.Y - 3}
	if p := f.Step(l, sceneOf(workingAt(t0, at(-60_000))), t0, clock.Full).Poses[snapID]; p != (Pose{}) {
		t.Fatalf("pose %+v", p)
	}
}

// pose/tests.rs:437 no snap-back past its window.
func TestNoSnapBackPastItsWindow(t *testing.T) {
	l := l120(t)
	f := laid(l, stub())
	f.history[snapID] = plus(l.HomeDesks[0].At, 50, 30)
	if p := f.Step(l, sceneOf(workingAt(at(-1800), at(-60_000))), t0, clock.Full).Poses[snapID]; p != (Pose{}) {
		t.Fatalf("pose %+v", p)
	}
}

// pose/tests.rs:459 no snap-back without history.
func TestNoSnapBackWithoutHistory(t *testing.T) {
	l := l120(t)
	f := laid(l, stub())
	if p := f.Step(l, sceneOf(workingAt(t0, at(-60_000))), t0, clock.Full).Poses[snapID]; p != (Pose{}) {
		t.Fatalf("pose %+v", p)
	}
}

// pose/tests.rs:574 the snap-back is eased.
func TestTheSnapBackIsEased(t *testing.T) {
	l := l120(t)
	from := plus(l.HomeDesks[0].At, 20, 18)
	f := laid(l, stub())
	f.history[snapID] = from
	as := sceneOf(workingAt(t0, at(-60_000)))
	f.Step(l, as, t0, clock.Full)
	lg := f.walks[snapID].snapBack
	if lg == nil || lg.profile.DurationMS == 0 {
		t.Fatalf("snap-back leg %+v", lg)
	}
	d := lg.profile.DurationMS
	f.history[snapID] = from
	p := f.Step(l, as, t0.Add(millis(d/4)), clock.Full).Poses[snapID]
	if !p.Walking {
		t.Fatalf("pose %+v", p)
	}
	linear := physics.OnRoute(f.walks[snapID].path, physics.LegOf(d/4, d)).Traveled()
	if p.Segment.Traveled() >= linear {
		t.Fatalf("eased %d, linear %d", p.Segment.Traveled(), linear)
	}
}

// pose/tests.rs:630 the snap-back rearms on a new change.
func TestTheSnapBackRearmsOnANewChange(t *testing.T) {
	l := l120(t)
	f := laid(l, stub())
	f.history[snapID] = plus(l.HomeDesks[0].At, 50, 30)
	sl := workingAt(t0, at(-60_000))
	f.Step(l, sceneOf(sl), t0, clock.Full)
	if lg := f.walks[snapID].snapBack; lg == nil || !lg.startedAt.Equal(t0) {
		t.Fatalf("armed %+v", lg)
	}
	sl.StateStartedAt = at(400)
	f.history[snapID] = plus(l.HomeDesks[0].At, 40, 25)
	f.Step(l, sceneOf(sl), at(400), clock.Full)
	if lg := f.walks[snapID].snapBack; lg == nil || !lg.startedAt.Equal(at(400)) {
		t.Fatalf("rearmed %+v", lg)
	}
}

// pose/tests.rs:1889 the snap-back measures the routed leg.
func TestTheSnapBackMeasuresTheRoutedLeg(t *testing.T) {
	l := l120(t)
	d := l.HomeDesks[0]
	approach, chair := deskLegEndpoint(d, l)
	if chair == nil {
		t.Fatal("desk 0 has no approach cell")
	}
	prev := plus(d.At, 50, 30)
	detour := []layout.Point{prev, plus(prev, 0, 40), approach}
	f := laid(l, stub(detour...))
	f.history[snapID] = prev
	f.Step(l, sceneOf(workingAt(t0, at(-60_000))), t0, clock.Full)
	lg := f.walks[snapID].snapBack
	if lg == nil {
		t.Fatal("not armed")
	}
	want := physics.OctilePathLen(detour) + settleLen(approach, chair)
	straight := physics.OctilePathLen([]layout.Point{prev, approach}) + settleLen(approach, chair)
	if got := lg.profile.PathLenOctile; got != want || got <= straight {
		t.Fatalf("measured %d, want %d, straight %d", got, want, straight)
	}
}

// notes section 1: under Still a snap-back is instant.
func TestUnderStillASnapBackIsInstant(t *testing.T) {
	l := l120(t)
	f := laid(l, stub())
	f.history[snapID] = plus(l.HomeDesks[0].At, 50, 30)
	if p := f.Step(l, sceneOf(workingAt(t0, at(-60_000))), t0, clock.Still).Poses[snapID]; p != (Pose{}) {
		t.Fatalf("pose %+v", p)
	}
}

// pose/tests.rs:1211 a wander interrupted by work does not teleport.
func TestAWanderInterruptedByWorkDoesNotTeleport(t *testing.T) {
	l := l120(t)
	desk := l.HomeDesks[0]
	seated := oracle(l, desk, &Pose{})
	id := tripID(t, "/intr/%d.jsonl", 1000)
	f := NewFloor(route.NewAStar())
	sl := old(id, t0, 0)
	as := sceneOf(sl)
	var last layout.Point
	var now time.Time
	found := false
	for i := range 1500 {
		now = t0.Add(time.Duration(i) * paintFrame)
		p := f.Step(l, as, now, clock.Full).Poses[id]
		last = oracle(l, desk, &p)
		if chebyshev(last, seated) > 30 {
			found = true
			break
		}
	}
	if !found {
		t.Fatal("never left the desk")
	}
	detail := "Edit"
	sl.State = agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: agent.ToolEdit})
	sl.StateStartedAt = now
	for i := 1; i <= 45; i++ {
		p := f.Step(l, as, now.Add(time.Duration(i)*paintFrame), clock.Full).Poses[id]
		cur := oracle(l, desk, &p)
		if d := chebyshev(cur, last); d > maxFrameStepPx {
			t.Fatalf("frame %d jumped %d px", i, d)
		}
		last = cur
	}
}

// pixel_painter/tests.rs:4655 a working agent releases its seat.
func TestAWorkingAgentReleasesItsSeat(t *testing.T) {
	l, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 160), new(16), 0)
	if !ok {
		t.Fatal("no layout")
	}
	id := fromPath("/p/claim-release.jsonl")
	sl := idleAt(id, 0, t0, 0)
	as := sceneOf(sl)
	f := NewFloor(route.NewAStar())
	var now time.Time
	for step := range 2001 {
		ms := int64(step) * 250
		if step == 2000 {
			t.Fatal("never rested at a seat")
		}
		now = at(ms)
		p := f.Step(l, as, now, clock.Full).Poses[id]
		if !p.Walking && p.Rest == AtWaypoint && l.Waypoints[p.Waypoint].Piece.Occupies {
			break
		}
	}
	if tg := f.walks[id].wander.target; !tg.named {
		t.Fatalf("the target %+v names nothing", tg)
	}
	detail := "Edit"
	sl.State = agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: agent.ToolEdit})
	sl.StateStartedAt = now.Add(250 * time.Millisecond)
	f.Step(l, as, now.Add(250*time.Millisecond), clock.Full)
	if f.walks[id].wander.target.named {
		t.Fatal("a working agent still holds its seat")
	}
}

// restAtSeat steps the first named-seat agent of l240 until it rests at its
// waypoint; it returns the floor, slot, scene, the instant and the seat cell.
func restAtSeat(t *testing.T, l *layout.Scene) (*Floor, *agent.Slot, *agent.Scene, time.Time, layout.Point) {
	t.Helper()
	id := histAgents(t, l)[0]
	f := NewFloor(route.NewAStar())
	sl := idleAt(id, 0, t0, 120*time.Second)
	as := sceneOf(sl)
	for ms := int64(0); ms <= 120_000; ms += 250 {
		p := f.Step(l, as, at(ms), clock.Full).Poses[id]
		if !p.Walking && p.Rest == AtWaypoint {
			tg := f.walks[id].wander.target
			if tg.seat == nil {
				t.Fatal("the agent rests at a waypoint with no seat")
			}
			return f, sl, as, at(ms), *tg.seat
		}
	}
	t.Fatal("never rested at a waypoint")
	return nil, nil, nil, time.Time{}, layout.Point{}
}

// pose/mod.rs:473-477: a work burst shorter than the stale gap forgets the
// seat with the claim, so the agent going Idle again is not drawn at, or
// settling from, the old seat.
func TestAShortWorkBurstForgetsTheSeat(t *testing.T) {
	l := l240(t)
	f, sl, as, now, seat := restAtSeat(t, l)
	id := sl.ID
	other := fromPath("/short/other.jsonl")
	if !f.spotClaims(other).holds(f.walks[id].wander.target.waypoint) {
		t.Fatal("the resting agent does not hold its seat")
	}
	detail := "Edit"
	sl.State = agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: agent.ToolEdit})
	sl.StateStartedAt = now.Add(250 * time.Millisecond)
	f.Step(l, as, sl.StateStartedAt, clock.Full)
	tg := f.walks[id].wander.target
	if tg.named || tg.seat != nil || tg.carriesCoffee() {
		t.Fatalf("the released target %+v keeps its seat or coffee", tg)
	}
	if len(f.spotClaims(other)) != 0 {
		t.Fatalf("the released spot is still claimed: %v", f.spotClaims(other))
	}
	sl.State = agent.IdleActivity()
	sl.StateStartedAt = now.Add(2 * time.Second)
	p := f.Step(l, as, sl.StateStartedAt, clock.Full).Poses[id]
	if p.Rest == AtWaypoint || f.history[id] == seat {
		t.Fatalf("idle again: pose %+v, history %v, old seat %v", p, f.history[id], seat)
	}
}

// pose/mod.rs:262, 414: the exit outranks a snap-back under way and starts
// where the snap-back walker is drawn.
func TestAnExitDuringASnapBackStartsWhereItIsDrawn(t *testing.T) {
	l := l120(t)
	f := laid(l, route.NewAStar())
	f.history[snapID] = plus(l.HomeDesks[0].At, 50, 30)
	sl := workingAt(t0, at(-60_000))
	as := sceneOf(sl)
	now := t0
	var drawn layout.Point
	for i := range 6 {
		now = t0.Add(time.Duration(i) * paintFrame)
		if !f.Step(l, as, now, clock.Full).Poses[snapID].Walking {
			t.Fatalf("frame %d not walking", i)
		}
		drawn = f.history[snapID]
	}
	sl.ExitingAt = &now
	p := f.Step(l, as, now.Add(paintFrame), clock.Full).Poses[snapID]
	if !p.Walking || chebyshev(p.Segment.From(), drawn) > 2 {
		t.Fatalf("exit frame %+v does not start at the drawn %v", p, drawn)
	}
	if w := f.walks[snapID].exit; w == nil || w.from != drawn {
		t.Fatalf("exit leg %+v, drawn %v", w, drawn)
	}
}
