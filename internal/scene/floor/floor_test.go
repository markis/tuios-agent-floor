package floor

import (
	"cmp"
	"fmt"
	"math"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
)

var epoch = time.Unix(0, 0).UTC()

// makeScene is n idle agents, maxDesks a floor, seated from the ground floor up
// (floor/tests.rs make_scene).
func makeScene(n, maxDesks int) *agent.Scene {
	s := agent.UniformScene(maxDesks)
	for i := range n {
		seat(s, i, &agent.FloorDesk{Floor: i / maxDesks, Index: i % maxDesks})
	}
	return s
}

// seat puts agent i of s at desk, nil for none.
func seat(s *agent.Scene, i int, desk *agent.FloorDesk) {
	now := epoch.Add(1_000_000 * time.Second)
	id := agent.FromParts("claude-code", fmt.Sprintf("/p/%d.jsonl", i))
	s.Agents[id] = &agent.Slot{
		ID:             id,
		Source:         "claude-code",
		Cwd:            "/repo",
		Label:          agent.CwdDerived(fmt.Sprintf("a%d", i)),
		StateStartedAt: now,
		LastEventAt:    now,
		CreatedAt:      now.Add(time.Duration(i) * time.Second),
		ArrivedAt:      &now,
		Desk:           desk,
	}
}

// desksOf is the desks s's agents hold, in floor and index order.
func desksOf(s *agent.Scene) []agent.FloorDesk {
	var desks []agent.FloorDesk
	for _, sl := range s.Agents {
		if sl.Desk != nil {
			desks = append(desks, *sl.Desk)
		}
	}
	slices.SortFunc(desks, func(a, b agent.FloorDesk) int {
		return cmp.Or(cmp.Compare(a.Floor, b.Floor), cmp.Compare(a.Index, b.Index))
	})
	return desks
}

func TestNumFloorsWithOverflow(t *testing.T) {
	if got := Count(makeScene(20, 16)); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
}

func TestNumFloorsExactFit(t *testing.T) {
	if got := Count(makeScene(16, 16)); got != 1 {
		t.Errorf("got %d floors, want 1", got)
	}
}

func TestNumFloorsEmpty(t *testing.T) {
	if got := Count(makeScene(0, 16)); got != 1 {
		t.Errorf("got %d floors, want 1", got)
	}
}

// Floor 0 seats 4 and floor 1 the rest: 6 agents span two floors.
func TestNumFloorsVariableCapacities(t *testing.T) {
	s := agent.NewScene(&[agent.MaxFloors]int{4, 8, 6, 4, 2})
	for i := range 6 {
		d := agent.FloorDesk{Floor: 0, Index: i}
		if i >= 4 {
			d = agent.FloorDesk{Floor: 1, Index: i - 4}
		}
		seat(s, i, &d)
	}
	if got := Count(s); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
}

// A desk past the top floor counts the building as tall as it can be, and one
// below the ground floor counts as none: neither is a floor.
func TestADeskPastTheTopFloorCountsOneBuilding(t *testing.T) {
	for _, tc := range []struct{ floor, want int }{
		{agent.MaxFloors - 1, agent.MaxFloors},
		{agent.MaxFloors, agent.MaxFloors},
		{agent.MaxFloors + 1, agent.MaxFloors},
		{math.MaxInt, agent.MaxFloors},
		{0, 1},
		{-1, 1},
		{math.MinInt, 1},
	} {
		s := makeScene(1, 1)
		for _, sl := range s.Agents {
			sl.Desk = &agent.FloorDesk{Floor: tc.floor}
		}
		if got := Count(s); got != tc.want {
			t.Errorf("a desk on floor %d: %d floors, want %d", tc.floor, got, tc.want)
		}
	}
}

// An agent with no desk is on no floor, so it opens none.
func TestAnUnseatedAgentOpensNoFloor(t *testing.T) {
	s := makeScene(3, 2)
	seat(s, 3, nil)
	if got := Count(s); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
	none := agent.UniformScene(0)
	seat(none, 0, nil)
	if got := Count(none); got != 1 {
		t.Errorf("only an unseated agent: %d floors, want 1", got)
	}
}

// One walking out still holds its desk, so its floor stays open.
func TestOneWalkingOutKeepsItsFloorOpen(t *testing.T) {
	s := makeScene(2, 1)
	for _, sl := range s.Agents {
		if sl.Desk.Floor == 1 {
			sl.ExitingAt = &epoch
		}
	}
	if got := Count(s); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
}

func TestAFloorsProjectionHoldsItsAgentsAtTheirOwnDesks(t *testing.T) {
	s := makeScene(20, 16)
	for floor, n := range []int{16, 4} {
		want := make([]agent.FloorDesk, n)
		for index := range want {
			want[index] = agent.FloorDesk{Floor: floor, Index: index}
		}
		if got := desksOf(Project(s, floor)); !slices.Equal(got, want) {
			t.Errorf("floor %d: %v, want %v", floor, got, want)
		}
	}
}

func TestEveryFloorCarriesTheDaysCount(t *testing.T) {
	s := makeScene(8, 2)
	today := agent.Today{Day: agent.Day{Year: 2027, Month: 1, Dom: 15}, Tokens: 1_200_000, ToolCalls: 38}
	s.Today = &today
	for floor := range 2 {
		if got := Project(s, floor).Today; got == nil || *got != today {
			t.Errorf("floor %d: %v, want %v: the sign upstairs reads it too", floor, got, today)
		}
	}
	s.Today = nil
	if got := Project(s, 0).Today; got != nil {
		t.Errorf("a day with no count: %v, want none", got)
	}
}

// A floor past the building's projects as an empty one: the last real floor's
// agents don't leak through.
func TestAFloorPastTheBuildingProjectsEmpty(t *testing.T) {
	s := makeScene(2*agent.MaxFloors, 2)
	if got := len(Project(s, agent.MaxFloors-1).Agents); got != 2 {
		t.Fatalf("the top floor holds %d, want 2", got)
	}
	for _, floor := range []int{agent.MaxFloors, agent.MaxFloors + 1, math.MaxInt, -1, math.MinInt} {
		if got := len(Project(s, floor).Agents); got != 0 {
			t.Errorf("floor %d projects %d agents", floor, got)
		}
	}
}

// Agents off a floor's desks are not in its projection: one unseated and one
// seated upstairs leave an empty ground floor as it is (the projection half of
// a_one_floor_session_steps_only_the_agents_at_its_desks).
func TestAOneFloorSessionStepsOnlyTheAgentsAtItsDesks(t *testing.T) {
	empty, off := makeScene(0, 8), makeScene(0, 8)
	seat(off, 0, nil)
	seat(off, 1, &agent.FloorDesk{Floor: 1})
	if got, want := Project(off, 0), Project(empty, 0); !got.Equal(want) || len(got.Agents) != 0 {
		t.Errorf("an agent off its desks is on the floor: %+v", got)
	}
	if got := len(Project(off, 1).Agents); got != 1 {
		t.Errorf("premise: the one upstairs is on its own floor, got %d there", got)
	}
}

// A projection can be changed without changing the scene it came from, but for
// the slots, which both hold and nobody changes.
func TestAProjectionSharesNothingButItsSlots(t *testing.T) {
	s := makeScene(4, 2)
	s.Today = &agent.Today{Tokens: 7}
	before := s.Clone()
	p := Project(s, 0)
	if p.Caps != s.Caps {
		t.Errorf("caps %v, want %v", p.Caps, s.Caps)
	}
	for id, sl := range p.Agents {
		if s.Agents[id] != sl {
			t.Errorf("slot %v is a copy", id)
		}
	}
	p.Today.Tokens = 8
	p.Caps[0] = 99
	clear(p.Agents)
	seat(p, 9, nil)
	if !s.Equal(before) {
		t.Errorf("the scene changed with its projection: %+v", s)
	}
}

// Every reader leaves a published scene as it found it.
func TestReadingASceneChangesNothing(t *testing.T) {
	s := makeScene(7, 3)
	seat(s, 7, nil)
	s.Today = &agent.Today{ToolCalls: 3}
	before := s.Clone()
	Count(s)
	for floor := range agent.MaxFloors {
		Project(s, floor)
	}
	if !s.Equal(before) {
		t.Errorf("got %+v, want %+v", s, before)
	}
}

func TestAnEmptySceneHasOneEmptyFloor(t *testing.T) {
	for name, s := range map[string]*agent.Scene{
		"zero value":   {},
		"no desks":     agent.UniformScene(0),
		"nobody in it": agent.UniformScene(16),
	} {
		if got := Count(s); got != 1 {
			t.Errorf("%s: %d floors, want 1", name, got)
		}
		p := Project(s, 0)
		if len(p.Agents) != 0 || p.Today != nil || p.Caps != s.Caps {
			t.Errorf("%s: projects %+v", name, p)
		}
		// A projection is a whole scene, so a reader may look agents up in it.
		if p.Agents == nil {
			t.Errorf("%s: projects no map", name)
		}
	}
}

// A desk index no layout has is still a desk on that floor: the agent counts
// there, and only the painter finds it has nowhere to draw it.
func TestADeskPastTheLayoutIsStillOnItsFloor(t *testing.T) {
	s := makeScene(1, 1)
	for i, index := range []int{10_000, math.MaxInt, -1} {
		seat(s, i+1, &agent.FloorDesk{Floor: 1, Index: index})
	}
	if got := Count(s); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
	if got := len(Project(s, 1).Agents); got != 3 {
		t.Errorf("floor 1 holds %d, want 3", got)
	}
}

// Sixty agents on four floors of fifteen, and a screen that seats fifteen on two:
// the two floors keep theirs, the other thirty have no desk and so no floor, and
// what was shown falls back to the top floor left.
func TestSixtyAgentsOnFourFloorsShrinkToTwo(t *testing.T) {
	const each = 15
	s := agent.NewScene(&[agent.MaxFloors]int{each, each, each, each})
	for i := range 4 * each {
		seat(s, i, nil)
	}
	s.SeatUnseated(func(*agent.Slot) bool { return true }, func(*agent.Slot) *time.Time { return nil })
	if got := Count(s); got != 4 {
		t.Fatalf("got %d floors, want 4", got)
	}
	var nav Nav
	if !nav.Navigate(3, Count(s)) {
		t.Fatal("the top floor is in the building")
	}
	kept := [2]*agent.Scene{Project(s, 0).Clone(), Project(s, 1).Clone()}

	s.SetCapacities(&[agent.MaxFloors]int{each, each}, epoch.Add(time.Hour))
	if got := Count(s); got != 2 {
		t.Errorf("got %d floors, want 2", got)
	}
	nav.Settle(Count(s))
	if got := nav.Current(); got != 1 {
		t.Errorf("floor %d shows, want the top one, 1", got)
	}
	seated := 0
	for floor := range agent.MaxFloors {
		p := Project(s, floor)
		seated += len(p.Agents)
		if floor < len(kept) {
			p.Caps = kept[floor].Caps
			if !p.Equal(kept[floor]) {
				t.Errorf("floor %d changed", floor)
			}
		} else if len(p.Agents) != 0 {
			t.Errorf("floor %d holds %d agents", floor, len(p.Agents))
		}
	}
	if want := 2 * each; seated != want || len(s.Agents)-seated != want {
		t.Errorf("%d seated of %d, want %d", seated, len(s.Agents), want)
	}
}
