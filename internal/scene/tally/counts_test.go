package tally

import (
	"fmt"
	"math"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/floor"
)

var epoch = time.Unix(0, 0).UTC()

// scene holds slots, in an office of sixteen desks a floor.
func scene(slots ...*agent.Slot) *agent.Scene {
	s := agent.UniformScene(16)
	for _, sl := range slots {
		s.Agents[sl.ID] = sl
	}
	return s
}

// slot is an agent named by key doing state, on floor 0.
func slot(key string, state agent.Activity) *agent.Slot {
	return &agent.Slot{
		ID:     agent.FromParts("claude-code", key),
		Source: "claude-code",
		State:  state,
		Desk:   &agent.FloorDesk{},
	}
}

func idle(key string) *agent.Slot           { return slot(key, agent.IdleActivity()) }
func requiresAction(key string) *agent.Slot { return slot(key, agent.RequiresActionActivity(nil)) }

// running runs a tool of kind that shows as detail.
func running(key, detail string, kind agent.ToolKind) *agent.Slot {
	return slot(key, agent.RunningActivity(&agent.ToolUse{Detail: &detail, Kind: kind}))
}

// onFloor is sl, moved to floor.
func onFloor(sl *agent.Slot, n int) *agent.Slot {
	sl.Desk = &agent.FloorDesk{Floor: n}
	return sl
}

// unseated is sl with no desk.
func unseated(sl *agent.Slot) *agent.Slot {
	sl.Desk = nil
	return sl
}

// exiting is sl on its way out.
func exiting(sl *agent.Slot) *agent.Slot {
	sl.ExitingAt = &epoch
	return sl
}

// counts is an office of so many of each, nobody walking out.
func counts(running, requiresAction, idle int) Counts {
	return Counts{Running: running, RequiresAction: requiresAction, Idle: idle, Total: running + requiresAction + idle}
}

func TestOfCountsEachStateOnce(t *testing.T) {
	s := scene(
		running("a", "Edit x", agent.ToolEdit),
		slot("b", agent.RunningActivity(nil)), // a turn that shows no tool runs too
		requiresAction("c"),
		idle("d"), idle("e"), idle("f"),
	)
	if got, want := Of(s), counts(2, 1, 3); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// One walking out is exiting, whatever it last did, and still of the total (the
// count half of footer_counts_agree_with_board_on_walkout).
func TestFooterCountsAgreeWithBoardOnWalkout(t *testing.T) {
	s := scene(
		running("a", "Edit a", agent.ToolEdit),
		running("b", "Bash b", agent.ToolBash),
		exiting(running("gone", "Edit x", agent.ToolEdit)),
	)
	if got, want := Of(s), (Counts{Running: 2, Exiting: 1, Total: 3}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
	for name, sl := range map[string]*agent.Slot{
		"running": running("x", "Edit", agent.ToolEdit), "asking": requiresAction("x"), "idle": idle("x"),
	} {
		if got, want := Of(scene(exiting(sl))), (Counts{Exiting: 1, Total: 1}); got != want {
			t.Errorf("%s: got %+v, want %+v", name, got, want)
		}
	}
}

// A floor counts the agents its projection draws, so one on a floor past the
// building's counts on none, and one with no desk neither.
func TestAFloorCountsTheAgentsItsProjectionDraws(t *testing.T) {
	s := scene(
		onFloor(idle("ground"), 0),
		onFloor(idle("top"), agent.MaxFloors-1),
		onFloor(idle("past"), agent.MaxFloors),
		onFloor(idle("far past"), math.MaxInt),
		onFloor(idle("below"), -1),
		onFloor(idle("far below"), math.MinInt),
		unseated(idle("nowhere")),
	)
	total := 0
	for i, got := range PerFloor(s) {
		if want := Of(floor.Project(s, i)); got != want {
			t.Errorf("floor %d: %+v, want %+v", i, got, want)
		}
		total += got.Total
	}
	if total != 2 {
		t.Errorf("%d agents on a floor, want 2", total)
	}
	if got, want := Of(s), counts(0, 0, 7); got != want {
		t.Errorf("the office: %+v, want %+v", got, want)
	}
	if got, want := Unseated(s), counts(0, 0, 1); got != want {
		t.Errorf("unseated: %+v, want %+v", got, want)
	}
}

// Every floor's counts are its own, in all four states.
func TestPerFloorKeepsFloorsApart(t *testing.T) {
	s := scene(
		onFloor(running("a", "Edit x", agent.ToolEdit), 0),
		onFloor(requiresAction("b"), 3),
		onFloor(idle("c"), 3),
		onFloor(exiting(idle("d")), 3),
		onFloor(idle("e"), 9),
	)
	want := [agent.MaxFloors]Counts{
		0: counts(1, 0, 0),
		3: {RequiresAction: 1, Idle: 1, Exiting: 1, Total: 3},
		9: counts(0, 0, 1),
	}
	if got := PerFloor(s); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// The office-wide halves of the footer's context
// (context_derives_the_office_wide_halves_from_the_full_scene, its gateway out).
func TestContextDerivesTheOfficeWideHalvesFromTheFullScene(t *testing.T) {
	s := scene(onFloor(requiresAction("up"), 1), unseated(requiresAction("waiting")), unseated(exiting(idle("leaving"))))
	if got := PerFloor(s)[1].RequiresAction; got != 1 {
		t.Errorf("the upstairs agent counts, got %d", got)
	}
	if got, want := Unseated(s), (Counts{RequiresAction: 1, Exiting: 1, Total: 2}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

// What the count half of a_one_floor_session_draws_and_counts_only_the_agents_at_its_desks
// pins: an unseated namesake that waits on its user changes nothing the floor shows.
func TestAOneFloorSessionDrawsAndCountsOnlyTheAgentsAtItsDesks(t *testing.T) {
	atDesks := scene(running("a", "Edit x", agent.ToolEdit))
	with := atDesks.Clone()
	waiting := unseated(requiresAction("b"))
	with.Agents[waiting.ID] = waiting
	busy := unseated(running("c", "Bash y", agent.ToolBash))
	with.Agents[busy.ID] = busy

	want, got := floor.Project(atDesks, 0), floor.Project(with, 0)
	if Of(want) != counts(1, 0, 0) || MoodOf(Of(with)).Kind != MoodAlert {
		t.Fatalf("premise: the floor has one running and the office one waiting, got %+v of %+v", Of(want), Of(with))
	}
	if Of(got) != Of(want) || MoodOf(Of(got)) != MoodOf(Of(want)) {
		t.Errorf("counts %+v, want %+v", Of(got), Of(want))
	}
	if g, w := fmt.Sprint(Tools(got)), fmt.Sprint(Tools(want)); g != w {
		t.Errorf("tools %s, want %s", g, w)
	}
}

// Whatever the scene, the four states add up to the total, and each agent is on
// one floor, unseated, or past the building.
func TestTheCountsAddUp(t *testing.T) {
	s := agent.UniformScene(4)
	past := 0
	for i := range 600 {
		sl := idle(fmt.Sprint("agent ", i))
		switch i % 3 {
		case 0:
			sl.State = agent.RunningActivity(nil)
		case 1:
			sl.State = agent.RequiresActionActivity(nil)
		}
		if i%7 == 0 {
			exiting(sl)
		}
		switch f := i % 13; {
		case f == 12:
			unseated(sl)
		case f >= agent.MaxFloors:
			past++
			fallthrough
		default:
			sl.Desk = &agent.FloorDesk{Floor: f, Index: 1_000_000 + i}
		}
		s.Agents[sl.ID] = sl
	}
	before := s.Clone()
	office, sum := Of(s), Unseated(s)
	for _, c := range PerFloor(s) {
		sum = Counts{
			sum.Running + c.Running, sum.RequiresAction + c.RequiresAction,
			sum.Idle + c.Idle, sum.Exiting + c.Exiting, sum.Total + c.Total,
		}
	}
	if office.Total != 600 || past == 0 || sum.Total+past != 600 {
		t.Errorf("office %+v, floors and unseated %+v, past the building %d", office, sum, past)
	}
	for name, c := range map[string]Counts{"office": office, "floors": sum} {
		if c.Running+c.RequiresAction+c.Idle+c.Exiting != c.Total {
			t.Errorf("%s: %+v does not add up", name, c)
		}
	}
	Tools(s)
	if !s.Equal(before) {
		t.Error("counting changed the scene")
	}
}

// Sixty agents on four floors shrunk to two: everyone still counts, thirty of
// them on no floor.
func TestSixtyAgentsShrunkToTwoFloorsAllCount(t *testing.T) {
	const each = 15
	s := agent.NewScene(&[agent.MaxFloors]int{each, each, each, each})
	for i := range 4 * each {
		sl := unseated(requiresAction(fmt.Sprint("agent ", i)))
		sl.CreatedAt = epoch.Add(time.Duration(i) * time.Second)
		s.Agents[sl.ID] = sl
	}
	s.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return nil })
	if got, want := Unseated(s), (Counts{}); got != want {
		t.Fatalf("got %+v, want nobody unseated", got)
	}
	s.SetCapacities(&[agent.MaxFloors]int{each, each}, epoch.Add(time.Hour))
	if got, want := Of(s), counts(0, 4*each, 0); got != want {
		t.Errorf("the office: %+v, want %+v", got, want)
	}
	if got, want := Unseated(s), counts(0, 2*each, 0); got != want {
		t.Errorf("unseated: %+v, want %+v", got, want)
	}
	if got, want := PerFloor(s), ([agent.MaxFloors]Counts{counts(0, each, 0), counts(0, each, 0)}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestAnEmptySceneCountsNobody(t *testing.T) {
	for name, s := range map[string]*agent.Scene{"zero value": {}, "nobody in it": scene()} {
		if got := Of(s); got != (Counts{}) {
			t.Errorf("%s: %+v", name, got)
		}
		if got := PerFloor(s); got != ([agent.MaxFloors]Counts{}) {
			t.Errorf("%s: %+v", name, got)
		}
		if got := Unseated(s); got != (Counts{}) {
			t.Errorf("%s: %+v", name, got)
		}
		if got := Tools(s); len(got) != 0 {
			t.Errorf("%s: %+v", name, got)
		}
	}
}
