// Package tally counts what the agents of a scene are doing, once for the
// footer, the board and the sign's light, so no two of them count apart, and
// words the day's count as each of them shows it. Nothing here draws, and nothing
// here changes the scene it is given.
package tally

import "tuios-agent-floor/internal/agent"

// Counts is how many agents are in each state. One walking out is Exiting
// whatever it last did, never folded into Idle, so a total holds the walkouts.
type Counts struct {
	// Running is the agents at work.
	Running int
	// RequiresAction is the agents waiting on their user.
	RequiresAction int
	// Idle is the agents between turns.
	Idle int
	// Exiting is the agents walking out.
	Exiting int
	// Total is every agent: the other four's sum.
	Total int
}

// add counts sl, exiting first.
func (c *Counts) add(sl *agent.Slot) {
	c.Total++
	if sl.ExitingAt != nil {
		c.Exiting++
		return
	}
	switch sl.State.Kind {
	case agent.ActivityRunning:
		c.Running++
	case agent.ActivityRequiresAction:
		c.RequiresAction++
	case agent.ActivityIdle:
		c.Idle++
	}
}

// Of counts every agent of s: the whole office's, or one floor's where s is its
// projection (floor.Project).
func Of(s *agent.Scene) Counts {
	var c Counts
	for _, sl := range s.Agents {
		c.add(sl)
	}
	return c
}

// PerFloor counts each floor of the whole office s: the agents its projection
// holds. One with no desk, or on a floor past the building's, is on none of them.
func PerFloor(s *agent.Scene) [agent.MaxFloors]Counts {
	var floors [agent.MaxFloors]Counts
	for _, sl := range s.Agents {
		if d := sl.Desk; d != nil && d.Floor >= 0 && d.Floor < agent.MaxFloors {
			floors[d.Floor].add(sl)
		}
	}
	return floors
}

// Unseated counts the agents of the whole office s that have no desk, which no
// floor's count holds.
func Unseated(s *agent.Scene) Counts {
	var c Counts
	for _, sl := range s.Agents {
		if sl.Desk == nil {
			c.add(sl)
		}
	}
	return c
}
