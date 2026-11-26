package agent

import (
	"sort"
	"time"
)

// SetCapacities takes a new layout at now. Whoever loses a desk to it is
// unseated, then everyone staying is seated as SeatUnseated says: the
// unseated take free desks, and an agent upstairs moves down to a free desk
// on a lower floor. Whoever takes a desk walks in from now.
func (s *Scene) SetCapacities(caps *[MaxFloors]int, now time.Time) {
	s.TakeCapacities(caps)
	s.SeatUnseated(func(*Slot) bool { return true }, func(*Slot) *time.Time { t := now; return &t })
}

// TakeCapacities takes caps, unseating whoever holds a desk their floor no
// longer has. It seats no one.
func (s *Scene) TakeCapacities(caps *[MaxFloors]int) {
	s.Caps = *caps
	for _, sl := range s.Agents {
		if d := sl.Desk; d != nil && (d.Floor < 0 || d.Floor >= MaxFloors || d.Index < 0 || d.Index >= caps[d.Floor]) {
			sl.Desk = nil
		}
	}
}

// SeatUnseated seats everyone staying, oldest first (ties by id), in one pass
// over the first free desk (lowest floor, then lowest index). An unseated
// agent takes it. An agent on a floor above 0 that is not walking out and
// that holds reports true takes it when it is on a lower floor than the
// agent's own, and the agent's old desk is free from then on. Each who takes
// a desk gets the ArrivedAt arrival returns for it. No one moves up or along
// their floor. A desk is free while no slot that holds reports true sits at it.
func (s *Scene) SeatUnseated(holds func(*Slot) bool, arrival func(*Slot) *time.Time) {
	taken := map[FloorDesk]bool{}
	var staying []*Slot
	for _, sl := range s.Agents {
		held := sl.Desk != nil && holds(sl)
		if held {
			taken[*sl.Desk] = true
		}
		if sl.Desk == nil && sl.ClaimsADesk() || held && sl.Desk.Floor > 0 && sl.ExitingAt == nil {
			staying = append(staying, sl)
		}
	}
	sort.Slice(staying, func(i, j int) bool {
		a, b := staying[i], staying[j]
		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.Before(b.CreatedAt)
		}
		return a.ID < b.ID
	})
	// The cursor rests on the first free desk. A desk freed by a move is on a
	// floor above the one taken, so ahead of it.
	var cursor FloorDesk
	for _, sl := range staying {
		if !s.advance(&cursor, taken) {
			return
		}
		if sl.Desk != nil {
			if cursor.Floor >= sl.Desk.Floor {
				continue
			}
			delete(taken, *sl.Desk)
		}
		d := cursor
		taken[d] = true
		sl.Desk = &d
		sl.ArrivedAt = arrival(sl)
	}
}

// advance moves at to the first free desk from it on, and reports whether
// there is one.
func (s *Scene) advance(at *FloorDesk, taken map[FloorDesk]bool) bool {
	for at.Floor < MaxFloors {
		switch {
		case at.Index >= s.Caps[at.Floor]:
			*at = FloorDesk{at.Floor + 1, 0}
		case taken[*at]:
			at.Index++
		default:
			return true
		}
	}
	return false
}
