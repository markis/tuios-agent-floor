package agent

import (
	"testing"
	"time"
)

var epoch = time.Unix(0, 0).UTC()

// sceneHolding builds a scene of caps holding desks, each slot one second
// younger than the last.
func sceneHolding(caps *[MaxFloors]int, desks []*FloorDesk) (*Scene, []ID) {
	s := NewScene(caps)
	ids := make([]ID, len(desks))
	for i, at := range desks {
		id := FromParts("claude-code", string(rune('a'+i)))
		ids[i] = id
		slot := makeSlot(id, 0)
		slot.Desk = at
		slot.CreatedAt = epoch.Add(time.Duration(i) * time.Second)
		s.Agents[id] = slot
	}
	return s, ids
}

func desk(f, i int) *FloorDesk { d := FloorDesk{f, i}; return &d }

func desksOf(s *Scene, ids []ID) []*FloorDesk {
	out := make([]*FloorDesk, len(ids))
	for i, id := range ids {
		out[i] = s.Agents[id].Desk
	}
	return out
}

func sameDesks(t *testing.T, got, want []*FloorDesk) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("len %d vs %d", len(got), len(want))
	}
	for i := range got {
		if (got[i] == nil) != (want[i] == nil) || got[i] != nil && *got[i] != *want[i] {
			t.Fatalf("desk %d: got %v want %v", i, got[i], want[i])
		}
	}
}

func TestUnseatedTakesFirstFreeDeskPastEmptyFloor(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1, 0, 2}, []*FloorDesk{desk(0, 0), nil, nil, nil})
	s.SeatUnseated(func(*Slot) bool { return true }, func(*Slot) *time.Time { return nil })
	sameDesks(t, desksOf(s, ids), []*FloorDesk{desk(0, 0), desk(2, 0), desk(2, 1), nil})
}

func TestShrinkMovesNoOneOnAnotherFloor(t *testing.T) {
	all := []*FloorDesk{desk(0, 0), desk(0, 1), desk(1, 0), desk(1, 1)}
	s, ids := sceneHolding(&[MaxFloors]int{2, 2}, all)
	s.SetCapacities(&[MaxFloors]int{1, 2}, epoch)
	sameDesks(t, desksOf(s, ids), []*FloorDesk{desk(0, 0), nil, desk(1, 0), desk(1, 1)})
	s.SetCapacities(&[MaxFloors]int{2, 2}, epoch)
	sameDesks(t, desksOf(s, ids), all)
}

func TestFreeDeskGoesToOldestUnseatedNeverToOneWalkingOut(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{3}, []*FloorDesk{nil, nil, nil})
	exit := epoch
	s.Agents[ids[0]].ExitingAt = &exit
	s.SeatUnseated(func(*Slot) bool { return true }, func(*Slot) *time.Time { return nil })
	sameDesks(t, desksOf(s, ids), []*FloorDesk{nil, desk(0, 0), desk(0, 1)})
}

func TestOldestFirstTiesBreakByID(t *testing.T) {
	s := NewScene(&[MaxFloors]int{1})
	a, b := makeSlot(7, 0), makeSlot(3, 0)
	a.Desk, b.Desk = nil, nil
	a.CreatedAt, b.CreatedAt = epoch, epoch
	s.Agents[7], s.Agents[3] = a, b
	s.SeatUnseated(func(*Slot) bool { return true }, func(*Slot) *time.Time { return nil })
	if b.Desk == nil || a.Desk != nil {
		t.Fatal("lower id must win a tie")
	}
}

func TestLayoutThatSeatsAnAgentWalksItInFromThen(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1}, []*FloorDesk{desk(0, 0), nil})
	kept := s.Agents[ids[0]].ArrivedAt
	later := epoch.Add(600 * time.Second)
	s.SetCapacities(&[MaxFloors]int{2}, later)
	if got := s.Agents[ids[0]].ArrivedAt; got == nil || kept == nil || !got.Equal(*kept) {
		t.Fatalf("kept desk changed its walk: %v vs %v", got, kept)
	}
	if got := s.Agents[ids[1]].ArrivedAt; got == nil || !got.Equal(later) {
		t.Fatalf("seated agent arrival %v want %v", got, later)
	}
}

func TestHoldsDecidesWhichDesksAreTaken(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1}, []*FloorDesk{desk(0, 0), nil})
	// The holder does not hold its desk, so the unseated one may take it too.
	s.SeatUnseated(func(sl *Slot) bool { return sl.ID != ids[0] }, func(*Slot) *time.Time { return nil })
	if d := s.Agents[ids[1]].Desk; d == nil || *d != (FloorDesk{0, 0}) {
		t.Fatalf("got %v", d)
	}
}

func TestTotalCapacitySumsAllFloors(t *testing.T) {
	if got := NewScene(&[MaxFloors]int{4, 8, 6, 4, 2}).TotalCapacity(); got != 24 {
		t.Fatalf("got %d", got)
	}
	if got := UniformScene(8).TotalCapacity(); got != 80 {
		t.Fatalf("got %d", got)
	}
}

func TestSetCapacitiesIgnoresDesksPastTheLastFloor(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1}, []*FloorDesk{desk(MaxFloors, 0)})
	s.SetCapacities(&[MaxFloors]int{1}, epoch)
	if d := s.Agents[ids[0]].Desk; d == nil || *d != (FloorDesk{0, 0}) {
		t.Fatalf("an out-of-range desk must be unseated then re-seated, got %v", d)
	}
}

func seatAll(s *Scene) {
	s.SeatUnseated(func(*Slot) bool { return true }, func(*Slot) *time.Time { return nil })
}

func TestAGrowingLayoutBringsAgentsDownstairs(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1, 1, 1, 1}, []*FloorDesk{desk(0, 0), desk(1, 0), desk(2, 0), desk(3, 0)})
	was := s.Agents[ids[0]].ArrivedAt
	s.SetCapacities(&[MaxFloors]int{3, 2}, epoch)
	sameDesks(t, desksOf(s, ids), []*FloorDesk{desk(0, 0), desk(0, 1), desk(0, 2), desk(1, 0)})
	if got := s.Agents[ids[1]].ArrivedAt; got == nil || !got.Equal(epoch) {
		t.Errorf("b arrived at %v, want %v", got, epoch)
	}
	if s.Agents[ids[0]].ArrivedAt != was {
		t.Error("a was moved")
	}
}

func TestTheOldestUpstairsComesDownFirst(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1, 1, 1}, []*FloorDesk{desk(0, 0), desk(2, 0), desk(1, 0)})
	delete(s.Agents, ids[0])
	seatAll(s)
	sameDesks(t, desksOf(s, ids[1:]), []*FloorDesk{desk(0, 0), desk(1, 0)})
}

func TestAMoveDownFreesItsDeskForTheNextUp(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1, 1, 1}, []*FloorDesk{desk(0, 0), desk(1, 0), desk(2, 0)})
	delete(s.Agents, ids[0])
	seatAll(s)
	sameDesks(t, desksOf(s, ids[1:]), []*FloorDesk{desk(0, 0), desk(1, 0)})
}

func TestOneWalkingOutStaysUpstairs(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1, 1}, []*FloorDesk{desk(0, 0), desk(1, 0)})
	exit := epoch
	s.Agents[ids[1]].ExitingAt = &exit
	delete(s.Agents, ids[0])
	seatAll(s)
	sameDesks(t, desksOf(s, ids[1:]), []*FloorDesk{desk(1, 0)})
}

func TestNoOneMovesAlongTheirOwnFloor(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{3}, []*FloorDesk{desk(0, 2), desk(0, 1)})
	seatAll(s)
	sameDesks(t, desksOf(s, ids), []*FloorDesk{desk(0, 2), desk(0, 1)})
}

func TestAMoverAndTheUnseatedShareTheFreeDesks(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{2, 1}, []*FloorDesk{desk(0, 0), desk(1, 0), nil})
	seatAll(s)
	sameDesks(t, desksOf(s, ids), []*FloorDesk{desk(0, 0), desk(0, 1), desk(1, 0)})
}

// An agent moved downstairs takes its new desk with the arrival given, so it
// walks in on its new floor from then.
func TestAMoverDownstairsWalksInFromItsArrival(t *testing.T) {
	s, ids := sceneHolding(&[MaxFloors]int{1, 1}, []*FloorDesk{desk(0, 0), desk(1, 0)})
	delete(s.Agents, ids[0])
	s.SeatUnseated(func(*Slot) bool { return true }, func(*Slot) *time.Time { t := epoch; return &t })
	mover := s.Agents[ids[1]]
	sameDesks(t, []*FloorDesk{mover.Desk}, []*FloorDesk{desk(0, 0)})
	if mover.ArrivedAt == nil || !mover.ArrivedAt.Equal(epoch) {
		t.Errorf("the mover arrived at %v, want %v", mover.ArrivedAt, epoch)
	}
}
