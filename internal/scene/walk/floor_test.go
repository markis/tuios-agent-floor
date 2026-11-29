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

// t0 is pose/tests.rs's clock: UNIX_EPOCH + 1_700_000_000 s.
var t0 = time.Unix(1_700_000_000, 0)

// paintFrame is the repaint beat (anim.rs:102-107 PAINT_FRAME).
const paintFrame = time.Second / 30

// stubRouter returns path, or [from, to] when empty, and records NewLayout
// zones (pose/tests.rs StubRouter).
type stubRouter struct {
	path  []layout.Point
	zones []layout.Bounds
}

func stub(path ...layout.Point) *stubRouter { return &stubRouter{path: path} }

func (r *stubRouter) Route(_ *layout.Mask, from, to, _ layout.Point) []layout.Point {
	if len(r.path) == 0 {
		return []layout.Point{from, to}
	}
	return r.path
}

func (r *stubRouter) NewLayout(z layout.Bounds) { r.zones = append(r.zones, z) }

var snapID = agent.FromParts("claude-code", "/snap.jsonl")

// runningSlot is pose/tests.rs:44-63 running_slot: Running Edit at desk {0,0},
// arrived (and created) at arrived.
func runningSlot(arrived time.Time) *agent.Slot {
	a := arrived
	detail := "Edit"
	return &agent.Slot{
		ID:          snapID,
		Source:      "claude-code",
		Cwd:         "/p",
		State:       agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: agent.ToolEdit}),
		LastEventAt: arrived,
		CreatedAt:   arrived,
		ArrivedAt:   &a,
		Desk:        &agent.FloorDesk{},
	}
}

// entrySlot is pose/tests.rs:65-69 entry_slot: the same, Idle.
func entrySlot(arrived time.Time) *agent.Slot {
	s := runningSlot(arrived)
	s.State = agent.IdleActivity()
	return s
}

func sceneOf(slots ...*agent.Slot) *agent.Scene {
	as := agent.UniformScene(200)
	for _, s := range slots {
		as.Agents[s.ID] = s
	}
	return as
}

func at(ms int64) time.Time { return t0.Add(time.Duration(ms) * time.Millisecond) }

// pose/tests.rs:525 derive_with_routing_returns_none_without_a_desk_in_the_layout.
func TestNoPoseWithoutADeskInTheLayout(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	f.Step(l, sceneOf(), t0, clock.Full) // lay the layout first: a new one clears the history
	f.history[snapID] = layout.Point{X: 1, Y: 2}
	for _, d := range []*agent.FloorDesk{{Index: 999}, nil} {
		sl := entrySlot(t0)
		sl.Desk = d
		fr := f.Step(l, sceneOf(sl), at(100), clock.Full)
		if _, ok := fr.Poses[snapID]; ok {
			t.Fatalf("desk %v has a pose", d)
		}
	}
	if _, ok := f.history[snapID]; !ok {
		t.Fatal("history of a deskless agent was touched")
	}
}

// pose/tests.rs:539 requires_action_state_stays_seated_and_lets_the_bubble_say_so.
func TestRequiresActionStaysSeated(t *testing.T) {
	sl := entrySlot(t0.Add(-time.Minute))
	sl.State = agent.RequiresActionActivity(nil)
	fr := NewFloor(stub()).Step(l120(t), sceneOf(sl), t0, clock.Full)
	if p, ok := fr.Poses[snapID]; !ok || p != (Pose{}) {
		t.Fatalf("pose = %+v, %v; want seated", p, ok)
	}
}

// design decision 4 / floor/mod.rs:270-277: a floor drops what it no longer holds.
func TestALaterFloorForgetsWhoLeftIt(t *testing.T) {
	l := l120(t)
	f := NewFloor(stub())
	sl := entrySlot(t0)
	if p := f.Step(l, sceneOf(sl), at(10_000), clock.Full).Poses[snapID]; p.Walking {
		t.Fatal("seated at t0+10s expected")
	}
	f.history[snapID] = layout.Point{X: 5, Y: 5}
	stale := physics.WalkProfile(500, physics.Entry, snapID)
	f.walks[snapID] = &state{entry: &leg{startedAt: t0, profile: stale, from: layout.Point{X: 5, Y: 5}}}
	f.Step(l, sceneOf(), at(10_500), clock.Full)
	if _, ok := f.walks[snapID]; ok {
		t.Fatal("state kept while absent")
	}
	if _, ok := f.history[snapID]; ok {
		t.Fatal("history kept while absent")
	}
	back := entrySlot(at(11_000))
	p := f.Step(l, sceneOf(back), at(11_100), clock.Full).Poses[snapID]
	w := f.walks[snapID]
	if !p.Walking || w.entry == nil || w.entry.from != l.DoorThreshold || !w.entry.startedAt.Equal(at(11_000)) {
		t.Fatalf("pose %+v entry %+v", p, w.entry)
	}
}

// floor/mod.rs:236-268: a new layout starts the walks again.
func TestANewLayoutStartsTheWalksAgain(t *testing.T) {
	l := l120(t)
	other, _ := layout.Compute(worldtest.Office().Pack, layout.Full(168, 116), nil, 0)
	r := stub()
	f := NewFloor(r)
	as := sceneOf(entrySlot(t0))
	if !f.Step(l, as, at(500), clock.Full).Poses[snapID].Walking || len(r.zones) != 1 || r.zones[0] != l.Corridor {
		t.Fatalf("first layout: zones %v", r.zones)
	}
	if !f.Step(other, as, at(600), clock.Full).Poses[snapID].Walking {
		t.Fatal("not walking on the new layout")
	}
	w := f.walks[snapID]
	if w.entry.from != other.DoorThreshold || !w.entry.startedAt.Equal(t0) {
		t.Fatalf("entry %+v", w.entry)
	}
	if len(r.zones) != 2 || r.zones[1] != other.Corridor {
		t.Fatalf("zones %v", r.zones)
	}
	f.Step(l, as, at(700), clock.Full)
	if len(r.zones) != 3 {
		t.Fatalf("zones %v", r.zones)
	}
}

// Review Focus 3: a clock set back draws the walk at its start.
func TestAClockSetBackDrawsTheWalkAtItsStart(t *testing.T) {
	l := l120(t)
	p := NewFloor(route.NewAStar()).Step(l, sceneOf(entrySlot(t0)), t0.Add(-2*time.Second), clock.Full).Poses[snapID]
	if !p.Walking || p.Segment.At() != l.DoorThreshold {
		t.Fatalf("pose %+v at %v, door %v", p, p.Segment.At(), l.DoorThreshold)
	}
}

// Review Focus 3: a walk resumed after the window is over, not replayed.
func TestAWalkResumedLateIsOver(t *testing.T) {
	l := l120(t)
	f := NewFloor(route.NewAStar())
	as := sceneOf(entrySlot(t0))
	if !f.Step(l, as, at(500), clock.Full).Poses[snapID].Walking {
		t.Fatal("not walking at t0+500ms")
	}
	if p := f.Step(l, as, t0.Add(time.Hour), clock.Full).Poses[snapID]; p.Walking {
		t.Fatal("still walking an hour on")
	}
}

// Review Focus 2: every desk arriving at once.
func TestEveryDeskArrivingAtOnce(t *testing.T) {
	l, _ := layout.Compute(worldtest.Office().Pack, layout.Full(168, 116), nil, 0)
	slots := make([]*agent.Slot, 0, len(l.HomeDesks))
	for i := range l.HomeDesks {
		s := entrySlot(t0)
		s.ID = agent.FromParts("claude-code", "/every/"+string(rune('a'+i/26))+string(rune('a'+i%26))+".jsonl")
		s.Desk = &agent.FloorDesk{Index: i}
		slots = append(slots, s)
	}
	f := NewFloor(route.NewAStar())
	as := sceneOf(slots...)
	for id, p := range f.Step(l, as, at(100), clock.Full).Poses {
		if !p.Walking {
			t.Fatalf("%v not walking at t0+100ms", id)
		}
	}
	fr := f.Step(l, as, at(30_000), clock.Full)
	if len(fr.Poses) != len(slots) {
		t.Fatalf("%d poses, want %d", len(fr.Poses), len(slots))
	}
	for id, p := range fr.Poses {
		if p.Walking {
			t.Fatalf("%v still walking at t0+30s", id)
		}
	}
}
