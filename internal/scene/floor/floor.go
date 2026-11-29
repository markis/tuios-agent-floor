// Package floor is the building the agents sit in: how many floors it has, who is
// on each, which one is shown, and how many desks each has at a screen's size.
//
// Nothing here draws and nothing here changes the scene it is given. Which desk
// an agent has is the scene's to say; whether its floor's layout has that desk is
// the painter's, so one whose index no layout has is on its floor all the same.
package floor

import "tuios-agent-floor/internal/agent"

// Count is how many floors s's building has: one past the highest an agent has a
// desk on, at least 1, at most agent.MaxFloors, since a desk's floor is any int.
// An agent with no desk is on no floor.
func Count(s *agent.Scene) int {
	top := 0
	for _, sl := range s.Agents {
		if sl.Desk != nil {
			top = max(top, min(sl.Desk.Floor, agent.MaxFloors-1))
		}
	}
	return top + 1
}

// Project is the scene floor i is drawn from: the agents with a desk on it, the
// whole office's count of the day, and its capacities. A floor nobody has a desk
// on, as one past the building's, is an empty one.
//
// It is a new scene, whose map, Today and Caps a reader may do with as it likes.
// The slots are s's own: a published scene's are never changed, so neither may
// these be, and the result is for reading, never for SetCapacities or
// SeatUnseated, which change slots.
func Project(s *agent.Scene, i int) *agent.Scene {
	p := agent.NewScene(&s.Caps)
	p.Today = agent.ClonePtr(s.Today)
	for id, sl := range s.Agents {
		if sl.Desk != nil && sl.Desk.Floor == i {
			p.Agents[id] = sl
		}
	}
	return p
}
