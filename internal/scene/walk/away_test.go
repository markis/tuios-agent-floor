package walk

import (
	"fmt"
	"maps"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// maxFrameStepPx is pose/tests.rs:920's largest frame-to-frame step.
const maxFrameStepPx = 20

// idleAt is an Idle slot at desk since started, arrived and created
// arrivedAgo before started (pose/tests.rs:2265-2276).
func idleAt(id agent.ID, desk int, started time.Time, arrivedAgo time.Duration) *agent.Slot {
	a := started.Add(-arrivedAgo)
	return &agent.Slot{
		ID: id, Source: "claude-code", Cwd: "/p",
		State:          agent.IdleActivity(),
		StateStartedAt: started, LastEventAt: a, CreatedAt: a, ArrivedAt: &a,
		Desk: &agent.FloorDesk{Index: desk},
	}
}

// tripper is pose/tests.rs:2265-2276: the first /tripper agent that takes a
// trip on cycle 0, Idle from t, arrived and created 120 s before.
func tripper(t *testing.T, at time.Time) *agent.Slot {
	t.Helper()
	for i := range 1000 {
		id := fromPath(fmt.Sprintf("/tripper/%d.jsonl", i))
		if takesTrip(id, 0) {
			return idleAt(id, 0, at, 120*time.Second)
		}
	}
	t.Fatal("no tripper")
	return nil
}

// old is the same id Idle with StateStartedAt = ArrivedAt = t - 120 s
// (pose/tests.rs entry_slot(old)).
func old(id agent.ID, t time.Time, desk int) *agent.Slot {
	sl := idleAt(id, desk, t.Add(-120*time.Second), 0)
	return sl
}

// tripID is the first path of prefix (%d) under limit whose agent takes a trip
// on cycle 0.
func tripID(t *testing.T, format string, limit int) agent.ID {
	t.Helper()
	for i := range limit {
		if id := fromPath(fmt.Sprintf(format, i)); takesTrip(id, 0) {
			return id
		}
	}
	t.Fatalf("no trip agent for %s", format)
	return 0
}

func chebyshev(a, b layout.Point) int { return max(abs(a.X-b.X), abs(a.Y-b.Y)) }

// restsAway is a pose resting somewhere but its desk.
func restsAway(p *Pose) bool { return !p.Walking && p.Rest != AtDesk }

// pose/tests.rs:2288 only_a_walking_frame_records_a_trips_route.
func TestOnlyAWalkingFrameRecordsATripsRoute(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	f := NewFloor(stub())
	as := sceneOf(sl)
	walked, stoppedAfter := 0, false
	for i := range 3000 {
		p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[sl.ID]
		if rec := f.walks[sl.ID].path != nil; rec != p.Walking {
			t.Fatalf("frame %d: route recorded %v, walking %v", i, rec, p.Walking)
		}
		if p.Walking {
			walked++
		} else if walked > 0 {
			stoppedAfter = true
		}
	}
	if walked == 0 || !stoppedAfter {
		t.Fatalf("walked %d frames, stopped after: %v", walked, stoppedAfter)
	}
}

// histKind classes id's first trip on l: 0 a named seat, 1 a named spot
// without one, 2 an aimless amble, -1 no trip.
func histKind(id agent.ID, l *layout.Scene) int {
	if !takesTrip(id, 0) {
		return -1
	}
	if isAimlessCycle(id, 0) {
		return 2
	}
	switch tg := resolveWanderTarget(id, 0, l, l.HomeDesks[0], nil); {
	case tg.named && tg.seat != nil:
		return 0
	case tg.named:
		return 1
	}
	return -1
}

// histAgents finds on l the three agents of pose/mod.rs:443-449: a trip to a
// named seat, to a named spot without one, and an aimless one.
func histAgents(t *testing.T, l *layout.Scene) [3]agent.ID {
	t.Helper()
	var ids [3]agent.ID
	var got [3]bool
	for i := range 20000 {
		id := fromPath(fmt.Sprintf("/hist/%d.jsonl", i))
		if k := histKind(id, l); k >= 0 && !got[k] {
			ids[k], got[k] = id, true
		}
		if got[0] && got[1] && got[2] {
			return ids
		}
	}
	t.Fatalf("agents found %v", got)
	return ids
}

// firstRest is the first pose of id alone on l, stepped every 250 ms up to
// 120 s, that rests away from its desk, and the floor it was drawn on.
func firstRest(t *testing.T, l *layout.Scene, id agent.ID) (Pose, *Floor) {
	t.Helper()
	f := NewFloor(route.NewAStar())
	as := sceneOf(idleAt(id, 0, t0, 120*time.Second))
	for ms := int64(0); ms <= 120_000; ms += 250 {
		if p := f.Step(l, as, at(ms), clock.Full).Poses[id]; restsAway(&p) {
			return p, f
		}
	}
	t.Fatal("never rested away")
	return Pose{}, nil
}

// pose/mod.rs:443-449: at a waypoint the history is where it is drawn.
func TestAtAWaypointTheHistoryIsWhereItIsDrawn(t *testing.T) {
	l := l240(t)
	ids := histAgents(t, l)
	aimless := ids[2]
	cases := []struct {
		name string
		id   agent.ID
	}{{"seat", ids[0]}, {"standing waypoint", ids[1]}, {"aimless", aimless}}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			tg := resolveWanderTarget(c.id, 0, l, l.HomeDesks[0], nil)
			p, f := firstRest(t, l, c.id)
			want := tg.dest
			if tg.seat != nil {
				want = *tg.seat
			}
			if c.id == aimless {
				if p.Rest != AtSpot || p.Spot != tg.dest {
					t.Fatalf("pose %+v, dest %v", p, tg.dest)
				}
			} else if p.Rest != AtWaypoint || p.Waypoint != tg.waypoint {
				t.Fatalf("pose %+v, waypoint %d", p, tg.waypoint)
			}
			if got := f.history[c.id]; got != want {
				t.Fatalf("history %v, want %v", got, want)
			}
		})
	}
}

// pose/tests.rs:298 a repeat step at the same now changes no wander.
func TestARepeatStepAtTheSameNowChangesNoWander(t *testing.T) {
	l := l120(t)
	id := tripID(t, "/idem/%d.jsonl", 1000)
	f := NewFloor(route.NewAStar())
	as := sceneOf(old(id, t0, 0))
	for i := range 200 {
		now := t0.Add(time.Duration(i) * paintFrame)
		first := f.Step(l, as, now, clock.Full).Poses[id]
		h := maps.Clone(f.history)
		for range 3 {
			if p := f.Step(l, as, now, clock.Full).Poses[id]; p != first || !maps.Equal(h, f.history) {
				t.Fatalf("frame %d: pose %+v then %+v", i, first, p)
			}
		}
	}
}

// pose/tests.rs:1074 wander legs approach the desk from an allowed side.
func TestWanderLegsApproachTheDeskFromAnAllowedSide(t *testing.T) {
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
	chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, l.HomeDesks[idx].At, l.HomeDesks[idx].Facing, l.Inner)
	id := tripID(t, "/deskleg/%d.jsonl", 3000)
	f := NewFloor(route.NewAStar())
	as := sceneOf(old(id, t0, idx))
	leaving, arriving := false, false
	for i := range 6000 {
		if p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[id]; !p.Walking {
			continue
		}
		path := f.walks[id].path
		if len(path) >= 2 && path[0] == chair {
			if path[1] != approach {
				t.Fatalf("leaving route %v, approach %v", path, approach)
			}
			leaving = true
		}
		if n := len(path); n >= 2 && path[n-1] == chair {
			if path[n-2] != approach {
				t.Fatalf("arriving route %v, approach %v", path, approach)
			}
			arriving = true
		}
	}
	if !leaving || !arriving {
		t.Fatalf("leaving %v, arriving %v", leaving, arriving)
	}
}

// pose/tests.rs:1284 a floor resumed after a gap does not replay.
func TestAFloorResumedAfterAGapDoesNotReplay(t *testing.T) {
	l := l120(t)
	id := tripID(t, "/floor/%d.jsonl", 1000)
	f := NewFloor(route.NewAStar())
	as := sceneOf(old(id, t0, 0))
	var prev layout.Point
	steps, worst := 0, 0
	for i := range 1120 {
		if i >= 60 && i < 1000 {
			continue
		}
		p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[id]
		cur := oracle(l, l.HomeDesks[0], &p)
		if i > 1000 {
			worst = max(worst, chebyshev(cur, prev))
			steps++
		}
		prev = cur
	}
	if steps == 0 || worst > maxFrameStepPx {
		t.Fatalf("%d steps, max step %d", steps, worst)
	}
}

// pose/tests.rs:1331 an exit while wandering walks out from where it is
// (Review Focus 1).
func TestAnExitWhileWanderingWalksOutFromWhereItIs(t *testing.T) {
	l, ok := layout.Compute(worldtest.Office().Pack, layout.Full(160, 120), new(4), 0)
	if !ok {
		t.Fatal("no layout")
	}
	desk := l.HomeDesks[0]
	seated := oracle(l, desk, &Pose{})
	id := tripID(t, "/exitw/%d.jsonl", 1000)
	f := NewFloor(route.NewAStar())
	sl := old(id, t0, 0)
	as := sceneOf(sl)
	var last layout.Point
	frame := -1
	var now time.Time
	for i := range 3000 {
		now = t0.Add(time.Duration(i) * paintFrame)
		p := f.Step(l, as, now, clock.Full).Poses[id]
		last = oracle(l, desk, &p)
		if chebyshev(last, seated) > maxFrameStepPx {
			frame = i
			break
		}
	}
	if frame < 0 {
		t.Fatal("never left the desk")
	}
	sl.ExitingAt = &now
	vanished := false
	for i := 1; i <= 199; i++ {
		p, has := f.Step(l, as, now.Add(time.Duration(i)*paintFrame), clock.Full).Poses[id]
		if !has {
			vanished = true
			break
		}
		cur := oracle(l, desk, &p)
		if d := chebyshev(cur, last); d > maxFrameStepPx {
			t.Fatalf("exit frame %d jumped %d px", i, d)
		}
		last = cur
	}
	if !vanished {
		t.Fatal("the leaver never reached the door")
	}
}

// walkerDwellMaxMS caps the seated dwell of a picked walker: the desk dwell is
// 15-30 s, so a walker leaves at 15-16.5 s and walks for the last 3.5 s or more
// of the 20 s (600 frame) window.
const walkerDwellMaxMS = 16_500

// walkerID is the first path of format (%d) whose agent takes a trip on the
// cycle old resumes at and leaves its desk early enough to walk in the window.
func walkerID(t *testing.T, format string) agent.ID {
	t.Helper()
	pack := worldtest.Office().Pack
	for i := range 5000 {
		id := fromPath(fmt.Sprintf(format, i))
		if takesTrip(id, 120_000/estWanderCycleMS(pack, id)) && seatedDwellMS(pack, id) <= walkerDwellMaxMS {
			return id
		}
	}
	t.Fatalf("no walker for %s", format)
	return 0
}

// pose/tests.rs:1796 wander is continuous across layouts and agents. Each
// geometry's agents are picked to leave their desks inside the 600-frame
// window, and a geometry that walks no frame fails.
func TestWanderIsContinuousAcrossLayoutsAndAgents(t *testing.T) {
	for _, g := range [][3]int{{120, 96, 0}, {120, 96, 7}, {160, 100, 3}, {96, 80, 11}, {200, 120, 5}} {
		l, ok := layout.Compute(worldtest.Office().Pack, layout.Full(g[0], g[1]), new(16), uint64(g[2]))
		if !ok || len(l.HomeDesks) == 0 || len(l.Waypoints) == 0 {
			continue
		}
		walked := 0
		for k := range min(4, len(l.HomeDesks)) {
			id := walkerID(t, fmt.Sprintf("/geo/%dx%d-%d/%d-%%d.jsonl", g[0], g[1], g[2], k))
			f := NewFloor(route.NewAStar())
			as := sceneOf(old(id, t0, k))
			var prev layout.Point
			worst := 0
			for i := range 600 {
				p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[id]
				if p.Walking {
					walked++
				}
				cur := oracle(l, l.HomeDesks[k], &p)
				if i > 0 {
					worst = max(worst, chebyshev(cur, prev))
				}
				prev = cur
			}
			if worst > maxFrameStepPx {
				t.Fatalf("%v desk %d: max step %d", g, k, worst)
			}
		}
		if walked == 0 {
			t.Fatalf("%v: no agent walked a frame", g)
		}
	}
}

// pose/mod.rs:443-449 (Review Focus 1, end to end): an agent resting at a
// waypoint that is made to leave walks out from where it is drawn, never from
// the desk.
func TestAnExitFromAWaypointStartsWhereItRests(t *testing.T) {
	l := l240(t)
	id := histAgents(t, l)[0]
	desk := l.HomeDesks[0]
	seated := oracle(l, desk, &Pose{})
	f := NewFloor(route.NewAStar())
	sl := idleAt(id, 0, t0, 120*time.Second)
	as := sceneOf(sl)
	var rested layout.Point
	var now time.Time
	for ms := int64(0); ; ms += 250 {
		if ms > 120_000 {
			t.Fatal("never rested at a waypoint")
		}
		now = at(ms)
		if p := f.Step(l, as, now, clock.Full).Poses[id]; !p.Walking && p.Rest == AtWaypoint {
			rested = oracle(l, desk, &p)
			break
		}
	}
	if chebyshev(rested, seated) <= maxFrameStepPx {
		t.Fatalf("the waypoint %v is beside the desk %v", rested, seated)
	}
	sl.ExitingAt = &now
	p := f.Step(l, as, now.Add(paintFrame), clock.Full).Poses[id]
	if !p.Walking {
		t.Fatalf("the first exit frame %+v does not walk", p)
	}
	if d := chebyshev(oracle(l, desk, &p), rested); d > maxFrameStepPx {
		t.Fatalf("the first exit frame is %d px from where it rested", d)
	}
}

// stepUntil steps f every paint frame from *i under m until done holds of the
// pose, failing after limit frames; *i is left on the next frame.
func stepUntil(
	t *testing.T, f *Floor, l *layout.Scene, as *agent.Scene, id agent.ID, i *int, m clock.Motion, limit int, done func(*Pose) bool,
) Pose {
	t.Helper()
	for range limit {
		p := f.Step(l, as, t0.Add(time.Duration(*i)*paintFrame), m).Poses[id]
		*i++
		if done(&p) {
			return p
		}
	}
	t.Fatalf("not done after %d frames", limit)
	return Pose{}
}

func walking(p *Pose) bool { return p.Walking }

// pose/tests.rs:2315 an exit after an instant walk back starts at the desk.
func TestAnExitAfterAnInstantWalkBackStartsAtTheDesk(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	f := NewFloor(stub())
	as := sceneOf(sl)
	i := 0
	stepUntil(t, f, l, as, sl.ID, &i, clock.Full, 3000, walking)
	stepUntil(t, f, l, as, sl.ID, &i, clock.Still, 6000, func(p *Pose) bool { return !p.Walking && p.Rest == AtDesk })
	now := t0.Add(time.Duration(i) * paintFrame)
	sl.ExitingAt = &now
	f.Step(l, as, now, clock.Full)
	chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, l.HomeDesks[0].At, l.HomeDesks[0].Facing, l.Inner)
	if w := f.walks[sl.ID]; w == nil || w.exit == nil || w.exit.from != chair {
		t.Fatalf("exit %+v, chair %v", f.walks[sl.ID].exit, chair)
	}
}

// pose/tests.rs:2358 a wander under way when Still comes on finishes.
func TestAWanderUnderWayWhenStillComesOnFinishes(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	f := NewFloor(stub())
	as := sceneOf(sl)
	i := 0
	stepUntil(t, f, l, as, sl.ID, &i, clock.Full, 3000, walking)
	if p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Still).Poses[sl.ID]; !p.Walking {
		t.Fatalf("the next frame under Still stopped walking: %+v", p)
	}
	i++
	stepUntil(t, f, l, as, sl.ID, &i, clock.Still, 3000, func(p *Pose) bool { return !p.Walking })
	var p Pose
	for ; i < 3000; i++ {
		p = f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Still).Poses[sl.ID]
		if p.Walking {
			t.Fatalf("frame %d walks under Still", i)
		}
	}
	if p != (Pose{}) {
		t.Fatalf("last frame %+v", p)
	}
}

// pose/tests.rs:2395 a walk back is timed as it sets off.
func TestAWalkBackIsTimedAsItSetsOff(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	f := NewFloor(stub())
	as := sceneOf(sl)
	i := 0
	stepUntil(t, f, l, as, sl.ID, &i, clock.Full, 3000, walking)
	stepUntil(t, f, l, as, sl.ID, &i, clock.Still, 3000, restsAway)
	p := stepUntil(t, f, l, as, sl.ID, &i, clock.Full, 3000, func(p *Pose) bool { return !restsAway(p) })
	if !p.Walking {
		t.Fatalf("the first frame past the rest is %+v, want walking", p)
	}
}

// pose/tests.rs:2432 Full after Still replays no overdue wander.
func TestFullAfterStillReplaysNoOverdueWander(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	phaseAt := func(f *Floor) phase { return f.walks[sl.ID].wander.phase }
	const frames = 6000
	back := -1
	probe := NewFloor(route.NewAStar())
	for i := 0; i < frames && back < 0; i++ {
		probe.Step(l, sceneOf(sl), t0.Add(time.Duration(i)*paintFrame), clock.Full)
		if phaseAt(probe) == phaseBack {
			back = i
		}
	}
	if back < 0 {
		t.Fatal("never walked back")
	}
	seatedFrames := int(10 * seatedDwellMS(worldtest.Office().Pack, sl.ID) * 30 / 1000)
	for _, stretch := range [][2]int{{back - 15, back + 180}, {0, seatedFrames}} {
		f := NewFloor(route.NewAStar())
		as := sceneOf(sl)
		changes := 0
		var prev phase
		for i := range stretch[1] + 30 {
			m := clock.Full
			if i >= stretch[0] && i < stretch[1] {
				m = clock.Still
			}
			f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), m)
			cur := phaseAt(f)
			if i >= stretch[1] && cur != prev {
				changes++
			}
			prev = cur
		}
		if changes > 1 {
			t.Fatalf("Still over %v: %d phase changes in the 30 frames after", stretch, changes)
		}
	}
}

// anim.rs:82-85 under Calm a wander keeps Full's pace.
func TestUnderCalmAWanderKeepsFullsPace(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	full, calm := NewFloor(stub()), NewFloor(stub())
	as := sceneOf(sl)
	for i := range 3000 {
		now := t0.Add(time.Duration(i) * paintFrame)
		a := full.Step(l, as, now, clock.Full).Poses[sl.ID]
		if b := calm.Step(l, as, now, clock.Calm).Poses[sl.ID]; a != b {
			t.Fatalf("frame %d: Full %+v, Calm %+v", i, a, b)
		}
	}
}

// design Decision 1: a subagent wanders like anyone.
func TestASubagentWandersLikeAnyone(t *testing.T) {
	l := l120(t)
	sl := tripper(t, t0)
	parent := fromPath("/parent.jsonl")
	sl.ParentID = &parent
	f := NewFloor(stub())
	as := sceneOf(sl)
	for i := range 3000 {
		if f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[sl.ID].Walking {
			return
		}
	}
	t.Fatal("a subagent never walked")
}

func classicOffice(t *testing.T) *layout.Scene {
	t.Helper()
	l, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 160), new(layout.ClassicOfficeDesks), 0)
	if !ok {
		t.Fatal("no layout")
	}
	return l
}

func officeAgents(prefix string, n int) []*agent.Slot {
	out := make([]*agent.Slot, 0, n)
	for i := range n {
		started := t0.Add(-time.Duration(5+(i*11)%80) * time.Second)
		out = append(out, idleAt(fromPath(fmt.Sprintf("/p/%s%d.jsonl", prefix, i)), i, started, 0))
	}
	return out
}

// pixel_painter/tests.rs:4511 no two agents ever share an exclusive spot
// (Review Focus 4).
func TestNoTwoAgentsEverShareAnExclusiveSpot(t *testing.T) {
	l := classicOffice(t)
	slots := officeAgents("seat", 16)
	f := NewFloor(route.NewAStar())
	as := sceneOf(slots...)
	visits := 0
	on := map[agent.ID]int{}
	for i := range 3600 {
		fr := f.Step(l, as, t0.Add(time.Duration(i)*250*time.Millisecond), clock.Full)
		held := map[int]agent.ID{}
		for _, sl := range slots {
			p := fr.Poses[sl.ID]
			if p.Walking || p.Rest != AtWaypoint || !l.Waypoints[p.Waypoint].Piece.Exclusive {
				delete(on, sl.ID)
				continue
			}
			if other, dup := held[p.Waypoint]; dup {
				t.Fatalf("step %d: waypoint %d held by %v and %v", i, p.Waypoint, other, sl.ID)
			}
			held[p.Waypoint] = sl.ID
			if on[sl.ID] != p.Waypoint+1 {
				visits++
				on[sl.ID] = p.Waypoint + 1
			}
		}
	}
	if visits <= 100 {
		t.Fatalf("%d exclusive visits", visits)
	}
}

// sofaSeats is the indexes of the three meeting sofa seats sharing the
// first one's Pos.Y and Group.
func sofaSeats(t *testing.T, l *layout.Scene) []int {
	t.Helper()
	var sofa []int
	for i, w := range l.Waypoints {
		if w.Piece.Name != "meeting_sofa_seat" {
			continue
		}
		if len(sofa) > 0 {
			if first := l.Waypoints[sofa[0]]; w.Pos.Y != first.Pos.Y || w.Group != first.Group {
				continue
			}
		}
		sofa = append(sofa, i)
		if !w.Piece.Exclusive {
			t.Fatalf("seat %d is not exclusive", i)
		}
	}
	if len(sofa) != 3 {
		t.Fatalf("sofa seats %v", sofa)
	}
	return sofa
}

// pixel_painter/tests.rs:4753 one meeting sofa seats three.
func TestOneMeetingSofaSeatsThree(t *testing.T) {
	l := classicOffice(t)
	sofa := sofaSeats(t, l)
	slots := officeAgents("sofa", 16)
	f := NewFloor(route.NewAStar())
	as := sceneOf(slots...)
	peak := 0
	for i := 0; i < 60000 && peak < 3; i++ {
		fr := f.Step(l, as, t0.Add(time.Duration(i)*250*time.Millisecond), clock.Full)
		seated := 0
		for _, sl := range slots {
			if p := fr.Poses[sl.ID]; !p.Walking && p.Rest == AtWaypoint && slices.Contains(sofa, p.Waypoint) {
				seated++
			}
		}
		peak = max(peak, seated)
	}
	if peak != 3 {
		t.Fatalf("peak %d on the sofa, want 3", peak)
	}
}

// claimPair finds on l two agents (A at desk 0, B at desk 1) whose first trip
// resolves, with no claims, to the same exclusive waypoint, B setting off well
// inside the dwell A holds it for.
type pair struct {
	a, b agent.ID
	wp   int
}

func claimPair(t *testing.T, l *layout.Scene) pair {
	t.Helper()
	exclusiveTarget := func(id agent.ID, desk int) (int, bool) {
		if !takesTrip(id, 0) || isAimlessCycle(id, 0) {
			return 0, false
		}
		tg := resolveWanderTarget(id, 0, l, l.HomeDesks[desk], nil)
		return tg.waypoint, tg.named && tg.piece.Exclusive
	}
	byWP := map[int][]agent.ID{}
	for i := range 20000 {
		id := fromPath(fmt.Sprintf("/claim/%d.jsonl", i))
		w, ok := exclusiveTarget(id, 0)
		if wb, okb := exclusiveTarget(id, 1); !ok || !okb || w != wb {
			continue
		}
		for _, prev := range byWP[w] {
			if seatedDwellMS(worldtest.Office().Pack, id)+2000 < dwellMS(l.Waypoints[w].Piece, prev) {
				return pair{prev, id, w}
			}
		}
		byWP[w] = append(byWP[w], id)
	}
	t.Fatal("no pair of agents sharing an exclusive waypoint")
	return pair{}
}

// holds is whether p rests at waypoint wp.
func holds(p *Pose, wp int) bool { return !p.Walking && p.Rest == AtWaypoint && p.Waypoint == wp }

// Task 2's carried review finding: advanceWander hands resolveWanderTarget the
// other agents' real claims. Agent A dwells at the one exclusive waypoint both
// would pick; B sets off while A holds it and must go elsewhere.
func TestAnOutTripNeverResolvesToASpotAnotherAgentHolds(t *testing.T) {
	l := l240(t)
	pr := claimPair(t, l)
	a, b, wp := pr.a, pr.b, pr.wp
	f := NewFloor(route.NewAStar())
	as := sceneOf(idleAt(a, 0, t0, 120*time.Second))
	step := func(i int) (Frame, time.Time) {
		now := t0.Add(time.Duration(i) * 250 * time.Millisecond)
		return f.Step(l, as, now, clock.Full), now
	}
	i := 0
	var now time.Time
	for {
		var fr Frame
		fr, now = step(i)
		if pa := fr.Poses[a]; holds(&pa, wp) {
			break
		}
		i++
		if i > 2000 {
			t.Fatal("A never reached the waypoint")
		}
	}
	// B joins now and bootstraps on cycle 0.
	as.Agents[b] = idleAt(b, 1, now, 120*time.Second)
	bOut := false
	for ; i < 2000; i++ {
		fr, _ := step(i)
		pa, pb := fr.Poses[a], fr.Poses[b]
		if !holds(&pa, wp) {
			break
		}
		if holds(&pb, wp) {
			t.Fatalf("step %d: B shares waypoint %d with A", i, wp)
		}
		if w := f.walks[b].wander; w.phase != phaseSeated {
			bOut = true
			if w.target.named && w.target.waypoint == wp {
				t.Fatalf("step %d: B's trip resolved to the waypoint A holds", i)
			}
		}
	}
	if !bOut {
		t.Fatal("B never set off while A held the waypoint")
	}
}
