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

// pose/tests.rs:694-699 exiting_slot.
func exitingSlot(exitingAt, created time.Time) *agent.Slot {
	s := runningSlot(exitingAt.Add(-30 * time.Second))
	s.CreatedAt = created
	e := exitingAt
	s.ExitingAt = &e
	s.ID = agent.FromParts("claude-code", "/exit/slot.jsonl")
	return s
}

func exitID() agent.ID { return agent.FromParts("claude-code", "/exit/slot.jsonl") }

// pose/tests.rs:809 exit_profile_snapshotted_once_not_on_subsequent_calls.
func TestTheExitProfileIsSnapshottedOnce(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	as := sceneOf(exitingSlot(t0, t0.Add(-time.Minute)))
	f.Step(l, as, t0, clock.Full)
	first := f.walks[exitID()].exit.startedAt
	f.Step(l, as, at(100), clock.Full)
	if second := f.walks[exitID()].exit.startedAt; !first.Equal(t0) || !second.Equal(first) {
		t.Fatalf("startedAt %v then %v", first, second)
	}
}

// pose/tests.rs:837 exit_far_completes_before_grace_window_no_vanish.
func TestAFarExitReachesTheDoorBeforeTheGraceEnds(t *testing.T) {
	l := l120(t)
	door, desk := l.DoorThreshold, l.HomeDesks[0]
	from := layout.Point{X: desk.At.X + 6, Y: desk.At.Y + 4}
	mid1 := layout.Point{X: from.X + 80, Y: from.Y}
	mid2 := layout.Point{X: mid1.X, Y: mid1.Y + 80}
	f := NewFloor(stub(from, mid1, mid2, door))
	sl := exitingSlot(t0.Add(-(agent.ExitGrace - 200*time.Millisecond)), t0.Add(-time.Minute))
	p, has := f.Step(l, sceneOf(sl), t0, clock.Full).Poses[exitID()]
	prof := f.walks[exitID()].exit.profile
	if has && p.Walking && uint64(p.Segment.Traveled())*20 < 19*uint64(prof.PathLenOctile) {
		t.Fatalf("traveled %d of %d", p.Segment.Traveled(), prof.PathLenOctile)
	}
	if prof.DurationMS <= 4200 {
		t.Fatalf("duration %d does not exceed the budget", prof.DurationMS)
	}
}

// pose/tests.rs:893 exit_uses_commute_speed_faster_than_wander.
func TestTheExitWalksAtCommuteSpeed(t *testing.T) {
	if physics.VCruiseCommute*physics.SpeedMultMin <= physics.VCruiseWander*physics.SpeedMultMax {
		t.Fatal("commute is not faster than wander")
	}
	f := NewFloor(stub())
	f.Step(l120(t), sceneOf(exitingSlot(t0, t0.Add(-time.Minute))), t0, clock.Full)
	if v := f.walks[exitID()].exit.profile.VCruise; v < physics.VCruiseCommute*physics.SpeedMultMin*0.99 {
		t.Fatalf("vcruise %v", v)
	}
}

// pose/tests.rs:1153 exit_walk_coordinates_are_continuous.
func TestTheExitWalkIsContinuous(t *testing.T) {
	l := l120(t)
	f := NewFloor(route.NewAStar())
	as := sceneOf(exitingSlot(t0, t0.Add(-time.Minute)))
	var prev layout.Point
	maxStep, walking := 0, 0
	for i := range 200 {
		p, has := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[exitID()]
		if f.walks[exitID()].path != nil {
			walking++
		}
		if !has { // walked out: the reference skips frames with no pose
			continue
		}
		cur := oracle(l, l.HomeDesks[0], &p)
		if i > 0 {
			maxStep = max(maxStep, abs(cur.X-prev.X), abs(cur.Y-prev.Y))
		}
		prev = cur
	}
	if walking <= 20 || maxStep > 20 {
		t.Fatalf("walking %d frames, max step %d", walking, maxStep)
	}
}

// pose/tests.rs:1166 exit_from_desk_rises_off_the_chair_via_the_approach_cell.
func TestAnExitFromTheDeskRisesOffTheChairViaTheApproachCell(t *testing.T) {
	l := l120(t)
	idx := -1
	for i, d := range l.HomeDesks {
		if _, ok := deskApproachCell(d, l); ok {
			idx = i
			break
		}
	}
	if idx < 0 {
		t.Fatal("no desk with an approach cell")
	}
	desk := l.HomeDesks[idx]
	chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, l.Inner)
	approach, _ := deskApproachCell(desk, l)
	sl := exitingSlot(t0, t0.Add(-5*time.Minute))
	sl.Desk = &agent.FloorDesk{Index: idx}
	f := NewFloor(stub())
	if !f.Step(l, sceneOf(sl), t0, clock.Full).Poses[exitID()].Walking {
		t.Fatal("a fresh exit must walk")
	}
	path := f.walks[exitID()].path
	if len(path) < 2 || path[0] != chair || path[1] != approach {
		t.Fatalf("path %v, want chair %v then approach %v", path, chair, approach)
	}
}

// pose/tests.rs:1331 exit_while_wandering_does_not_teleport_to_desk (its entry-walk leaver).
func TestALeaverMidEntryWalksOutFromWhereItIs(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	sl := entrySlot(t0)
	if !f.Step(l, sceneOf(sl), at(800), clock.Full).Poses[snapID].Walking {
		t.Fatal("setup: not walking in")
	}
	pt := f.history[snapID]
	e := at(833)
	sl.ExitingAt = &e
	if !f.Step(l, sceneOf(sl), at(833), clock.Full).Poses[snapID].Walking {
		t.Fatal("the leaver does not walk")
	}
	w := f.walks[snapID]
	if w.exit.from != pt || w.path[0] != pt {
		t.Fatalf("exit.from %v path %v, want %v", w.exit.from, w.path, pt)
	}
}

// rig is a floor, its layout and one slot.
type rig struct {
	f  *Floor
	l  *layout.Scene
	sl *agent.Slot
	as *agent.Scene
}

// resurrectRig walks a long-arrived slot out from t0.
func resurrectRig(t *testing.T, r route.Router) rig {
	t.Helper()
	l := l120(t)
	sl := entrySlot(t0.Add(-time.Hour))
	e := t0
	sl.ExitingAt = &e
	as := sceneOf(sl)
	f := NewFloor(r)
	f.Step(l, as, t0, clock.Full)
	return rig{f, l, sl, as}
}

// pose/tests.rs:1999 a_resurrect_after_the_walkout_arrived_re_enters_through_the_door.
func TestAResurrectAfterTheWalkoutArrivedReEntersThroughTheDoor(t *testing.T) {
	g := resurrectRig(t, stub())
	f, l, sl, as := g.f, g.l, g.sl, g.as
	arrived := t0.Add(agent.ExitGrace)
	if _, has := f.Step(l, as, arrived, clock.Full).Poses[snapID]; has {
		t.Fatal("setup: the walkout must have reached the door")
	}
	sl.ExitingAt = nil
	sl.StateStartedAt = arrived
	p := f.Step(l, as, arrived, clock.Full).Poses[snapID]
	if !p.Walking || p.Segment.From() != l.DoorThreshold {
		t.Fatalf("pose %+v from %v", p, p.Segment.From())
	}
	if f.walks[snapID].exit != nil {
		t.Fatal("the spent exit leg is kept")
	}
}

// pose/tests.rs:2045 a_resurrect_mid_walkout_re_enters_from_the_live_position.
func TestAResurrectMidWalkoutReEntersFromTheLivePosition(t *testing.T) {
	g := resurrectRig(t, stub())
	f, l, sl, as := g.f, g.l, g.sl, g.as
	mid := at(200)
	if !f.Step(l, as, mid, clock.Full).Poses[snapID].Walking {
		t.Fatal("setup: the walkout is not in flight")
	}
	live := f.history[snapID]
	sl.ExitingAt = nil
	sl.StateStartedAt = mid
	p := f.Step(l, as, mid, clock.Full).Poses[snapID]
	w := f.walks[snapID]
	if w.entry == nil || w.entry.from != live || live == l.DoorThreshold || !p.Walking {
		t.Fatalf("entry %+v live %v pose %+v", w.entry, live, p)
	}
}

// pose/tests.rs:2488 the_resurrect_check_reads_the_same_compressed_clock_as_the_exit_render.
func TestTheResurrectCheckReadsTheCompressedClock(t *testing.T) {
	far := make([]layout.Point, 24)
	for i := range far {
		x := 8
		if i%2 == 1 {
			x = 110
		}
		far[i] = layout.Point{X: x, Y: 20 + i*3}
	}
	g := resurrectRig(t, stub(far...))
	f, l, sl, as := g.f, g.l, g.sl, g.as
	p := f.walks[snapID].exit.profile
	if p.DurationMS+p.PauseMS <= 4200 {
		t.Fatalf("fixture inside the budget: %d+%d", p.DurationMS, p.PauseMS)
	}
	var arrivedAt uint64
	for ms := uint64(1); ms < 20_000; ms++ {
		if physics.WalkArrived(&p, exitElapsedMS(&p, ms)) {
			arrivedAt = ms
			break
		}
	}
	if arrivedAt == 0 || physics.WalkArrived(&p, arrivedAt) {
		t.Fatalf("arrival at %d does not tell the clocks apart", arrivedAt)
	}
	when := t0.Add(time.Duration(arrivedAt) * time.Millisecond)
	if _, ok := f.history[snapID]; !ok {
		t.Fatal("setup: no history")
	}
	sl.ExitingAt = nil
	sl.StateStartedAt = when
	f.Step(l, as, when, clock.Full)
	e := f.walks[snapID].entry
	if e == nil || !e.startedAt.Equal(when) || e.from != l.DoorThreshold {
		t.Fatalf("entry %+v", e)
	}
}

// design: a recurring id walks in again (floor/mod.rs:270-277 with the canceled-walkout take).
func TestARecurringIDWalksInAgain(t *testing.T) {
	g := resurrectRig(t, stub())
	f, l, sl, as := g.f, g.l, g.sl, g.as
	f.Step(l, as, at(5000), clock.Full)
	if _, has := f.Step(l, as, at(5000), clock.Full).Poses[snapID]; has {
		t.Fatal("setup: not gone")
	}
	sl.ExitingAt = nil
	a := at(5000)
	sl.ArrivedAt = &a
	p := f.Step(l, as, at(5100), clock.Full).Poses[snapID]
	w := f.walks[snapID]
	if !p.Walking || w.entry == nil || w.entry.from != l.DoorThreshold || w.exit != nil {
		t.Fatalf("pose %+v state %+v", p, w)
	}
}

// design Review Focus 3: a set-back clock draws the exit at its start.
func TestAClockSetBackDrawsTheExitAtItsStart(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	as := sceneOf(exitingSlot(t0, t0.Add(-time.Minute)))
	p := f.Step(l, as, at(-1000), clock.Full).Poses[exitID()]
	if !p.Walking || p.Segment.Traveled() != 0 {
		t.Fatalf("pose %+v", p)
	}
	if !f.Step(l, as, at(100), clock.Full).Poses[exitID()].Walking {
		t.Fatal("not walking at t0+100ms")
	}
}

// design Review Focus 3: a late-resumed exit is over.
func TestALateResumedExitIsOver(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	as := sceneOf(exitingSlot(t0, t0.Add(-time.Minute)))
	if _, has := f.Step(l, as, t0.Add(time.Hour), clock.Full).Poses[exitID()]; has {
		t.Fatal("a late exit still draws")
	}
}
