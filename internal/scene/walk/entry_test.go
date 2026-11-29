package walk

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
	"tuios-agent-floor/internal/scene/route"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// oracle is the frame top-left of sim/anchors.rs:150-178, an 8x12 sprite
// fitted into Inner (pose/tests.rs:926-961 character_top_left): walking
// At() - (4,12); at the desk the chair; at a waypoint its stand point less
// (4,7) for a seat to sit on and (4,12) otherwise; at a spot Spot - (4,12).
func oracle(s *layout.Scene, desk layout.HomeDesk, p *Pose) layout.Point {
	pt, dy := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, s.Inner), 12
	switch {
	case p.Walking:
		pt = p.Segment.At()
	case p.Rest == AtWaypoint:
		wp := s.Waypoints[p.Waypoint]
		pt = s.Stand(&wp, desk.At)
		if n := wp.Piece.Name; n == "couch_seat" || n == "meeting_sofa_seat" || n == "meeting_chair" {
			dy = 7
		}
	case p.Rest == AtSpot:
		pt = p.Spot
	}
	x, y := max(pt.X-4, 0), max(pt.Y-dy, 0)
	in := s.Inner
	return layout.Point{X: max(in.X, min(x, in.Right()-8)), Y: max(in.Y, min(y, in.Bottom()-12))}
}

// pose/tests.rs:71 the_entry_walk_keys_on_arrival_not_age (walk half).
func TestTheEntryWalkKeysOnArrivalNotAge(t *testing.T) {
	l := l120(t)
	old := runningSlot(t0)
	old.CreatedAt = t0.Add(-time.Hour)
	if !NewFloor(stub()).Step(l, sceneOf(old), at(1000), clock.Full).Poses[snapID].Walking {
		t.Fatal("an old slot that just arrived must walk")
	}
	none := runningSlot(t0)
	none.ArrivedAt = nil
	if NewFloor(stub()).Step(l, sceneOf(none), at(1000), clock.Full).Poses[snapID].Walking {
		t.Fatal("a slot with no ArrivedAt must sit")
	}
}

// pose/tests.rs:471 multi_segment_path_maps_progress_to_segment_via_octile_distance.
func TestMultiSegmentPathMapsProgressToSegmentViaOctileDistance(t *testing.T) {
	l := l120(t)
	door, end := l.DoorThreshold, l.HomeDesks[0].At
	mid := layout.Point{X: (door.X + end.X) / 2, Y: (door.Y + end.Y) / 2}
	f := NewFloor(stub(door, mid, end))
	p := f.Step(l, sceneOf(entrySlot(at(-400))), t0, clock.Full).Poses[snapID]
	if !p.Walking || p.Segment.From() != door || p.Segment.To() != mid {
		t.Fatalf("pose %+v from %v to %v", p, p.Segment.From(), p.Segment.To())
	}
	if p.Segment.Traveled() > physics.Straight(door, mid, physics.LegOf(1, 2)).Traveled() {
		t.Fatalf("traveled %d", p.Segment.Traveled())
	}
	if _, ok := f.history[snapID]; !ok {
		t.Fatal("history not set")
	}
}

// pose/tests.rs:501 at_waypoint_pose_records_position_to_history (its seated half).
func TestASeatedDrawForgetsWhereItWalked(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	f.Step(l, sceneOf(entrySlot(at(-60_000))), t0, clock.Full)
	if _, ok := f.history[snapID]; ok {
		t.Fatal("a seated draw left history")
	}
	as := sceneOf(entrySlot(t0))
	f.Step(l, as, at(500), clock.Full)
	if _, ok := f.history[snapID]; !ok {
		t.Fatal("a walking draw left no history")
	}
	f.Step(l, as, at(30_000), clock.Full)
	if _, ok := f.history[snapID]; ok {
		t.Fatal("seating kept the history")
	}
}

func nearFar(t *testing.T, l *layout.Scene) [2]int {
	t.Helper()
	var near, far int
	d := make([]uint32, len(l.HomeDesks))
	for i, h := range l.HomeDesks {
		d[i] = physics.OctileDistance(l.DoorThreshold, layout.Point{X: h.At.X + 6, Y: h.At.Y + 4})
		if d[i] < d[near] {
			near = i
		}
		if d[i] > d[far] {
			far = i
		}
	}
	if d[far] < d[near]*3/2 || d[far] == d[near] {
		t.Fatalf("far %d not 1.5x near %d", d[far], d[near])
	}
	return [2]int{near, far}
}

// pose/tests.rs:740 nearer_desk_arrives_before_farther_desk.
func TestANearerDeskArrivesBeforeAFartherDesk(t *testing.T) {
	l := l120(t)
	nf := nearFar(t, l)
	near, far := nf[0], nf[1]
	mk := func(i int) (*Floor, *agent.Scene, agent.ID) {
		s := entrySlot(t0)
		s.ID = agent.FromParts("claude-code", "/far/"+string(rune('0'+i%10))+".jsonl")
		s.Desk = &agent.FloorDesk{Index: i}
		return NewFloor(stub()), sceneOf(s), s.ID
	}
	fn, an, in := mk(near)
	ff, af, iff := mk(far)
	fn.Step(l, an, t0, clock.Full)
	ff.Step(l, af, t0, clock.Full)
	pr := fn.walks[in].entry.profile
	t1 := t0.Add(time.Duration(pr.DurationMS+pr.PauseMS+1) * time.Millisecond)
	if fn.Step(l, an, t1, clock.Full).Poses[in].Walking {
		t.Fatal("near desk must have arrived")
	}
	if !ff.Step(l, af, t1, clock.Full).Poses[iff].Walking {
		t.Fatal("far desk must still walk")
	}
}

// pose/tests.rs:777 five_same_created_at_agents_have_distinct_entry_durations.
func TestFiveAgentsArrivingTogetherWalkForDifferentTimes(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	durs := map[uint64]bool{}
	for i := range 5 {
		s := entrySlot(t0)
		s.ID = agent.FromParts("claude-code", "/stagger/"+string(rune('0'+i))+".jsonl")
		f.Step(l, sceneOf(s), t0, clock.Full)
		durs[f.walks[s.ID].entry.profile.DurationMS] = true
	}
	if len(durs) < 4 {
		t.Fatalf("durations %v", durs)
	}
}

// pose/tests.rs:918-974 entry_walk_coordinates_are_continuous.
func TestTheEntryWalkIsContinuous(t *testing.T) {
	l := l120(t)
	f := NewFloor(route.NewAStar())
	as := sceneOf(entrySlot(t0))
	var prev layout.Point
	maxStep, walking := 0, 0
	for i := range 150 {
		p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[snapID]
		cur := oracle(l, l.HomeDesks[0], &p)
		if i > 0 {
			maxStep = max(maxStep, abs(cur.X-prev.X), abs(cur.Y-prev.Y))
		}
		prev = cur
		if f.walks[snapID].path != nil {
			walking++
		}
	}
	if walking <= 20 || maxStep > 20 {
		t.Fatalf("walking %d frames, max step %d", walking, maxStep)
	}
}

// pose/tests.rs:1034 desk_entry_routes_around_the_desk_then_settles_onto_the_chair.
func TestTheDeskEntryRoutesAroundTheDeskThenSettlesOntoTheChair(t *testing.T) {
	l := l120(t)
	idx := slices.IndexFunc(l.HomeDesks, func(d layout.HomeDesk) bool { _, ok := deskApproachCell(d, l); return ok })
	if idx < 0 {
		t.Fatal("no desk with an approach cell")
	}
	desk := l.HomeDesks[idx]
	chair := layout.DeskWalkAnchorFacing(worldtest.Office().Pack, desk.At, desk.Facing, l.Inner)
	approach, _ := deskApproachCell(desk, l)
	sl := entrySlot(t0)
	sl.Desk = &agent.FloorDesk{Index: idx}
	f := NewFloor(stub())
	if !f.Step(l, sceneOf(sl), t0, clock.Full).Poses[snapID].Walking {
		t.Fatal("not walking")
	}
	want := []layout.Point{l.DoorThreshold, approach, chair}
	if got := f.walks[snapID].path; !slices.Equal(got, want) {
		t.Fatalf("path %v, want %v", got, want)
	}
}

// pose/tests.rs:1841 route_walking_pose_straight_leg_is_drawn_at_the_lerp_and_records_its_route.
func TestAStraightLegIsDrawnAtTheLerpAndRecordsItsRoute(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	from, to := layout.Point{X: 10, Y: 20}, layout.Point{X: 30, Y: 20}
	pose, at := f.routeWalkingPose(snapID, l, legPose{from: from, to: to, progress: physics.LegOf(1, 2)}, settle{})
	wantPath := []layout.Point{from, to}
	if pose.Segment != physics.Straight(from, to, physics.LegOf(1, 2)) ||
		!slices.Equal(f.walks[snapID].path, wantPath) || at != (layout.Point{X: 20, Y: 20}) {
		t.Fatalf("pose %+v path %v at %v", pose, f.walks[snapID].path, at)
	}
}

// pose/tests.rs:1928 route_walking_pose_cornered_walk_measures_trav*_along_the_whole_route (the linter's US locale rejects the
// reference's spelling of the measure; Go spells it Traveled).
func TestACorneredWalkMeasuresTraveledAlongTheWholeRoute(t *testing.T) {
	l := l120(t)
	path := []layout.Point{{X: 10, Y: 10}, {X: 30, Y: 10}, {X: 30, Y: 30}}
	f := NewFloor(stub(path...))
	for q := range uint64(5) {
		pr := physics.LegOf(q, 4)
		pose, _ := f.routeWalkingPose(snapID, l, legPose{from: path[0], to: path[2], progress: pr}, settle{})
		if pose.Segment != physics.OnRoute(path, pr) {
			t.Fatalf("q=%d: %+v", q, pose.Segment)
		}
	}
}

// pose/tests.rs:2163 under_still_no_walk_is_drawn (its "in" and "out").
func TestUnderStillNoWalkIsDrawn(t *testing.T) {
	l := l120(t)
	walked := func(m clock.Motion, sl *agent.Slot) [2]bool {
		var walked, first bool
		f := NewFloor(route.NewAStar())
		as := sceneOf(sl)
		for i := range 5 * 30 {
			_, has := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), m).Poses[snapID]
			if i == 0 {
				first = has
			}
			if f.walks[snapID] != nil && f.walks[snapID].path != nil {
				walked = true
			}
		}
		return [2]bool{walked, first}
	}
	out := func() *agent.Slot {
		sl := entrySlot(t0.Add(-time.Hour))
		e := t0
		sl.ExitingAt = &e
		return sl
	}
	for name, mk := range map[string]func() *agent.Slot{"in": func() *agent.Slot { return entrySlot(t0) }, "out": out} {
		if full := walked(clock.Full, mk()); !full[0] {
			t.Fatalf("%s: no walk under Full", name)
		}
		if still := walked(clock.Still, mk()); still[0] || (name == "out" && still[1]) {
			t.Fatalf("%s: a walk under Still (walked %v, first frame posed %v)", name, still[0], still[1])
		}
	}
}

// pose/tests.rs:2285 only_a_walking_frame_records_a_route (on the entry walk).
func TestOnlyAWalkingFrameRecordsARoute(t *testing.T) {
	l := l120(t)
	f := NewFloor(route.NewAStar())
	as := sceneOf(entrySlot(t0))
	walked, stopped := false, false
	for i := range 300 {
		p := f.Step(l, as, t0.Add(time.Duration(i)*paintFrame), clock.Full).Poses[snapID]
		if rec := f.walks[snapID].path != nil; rec != p.Walking {
			t.Fatalf("frame %d: walking %v, route recorded %v", i, p.Walking, rec)
		}
		walked = walked || p.Walking
		stopped = stopped || (walked && !p.Walking)
	}
	if !walked || !stopped {
		t.Fatalf("walked %v stopped %v", walked, stopped)
	}
}
