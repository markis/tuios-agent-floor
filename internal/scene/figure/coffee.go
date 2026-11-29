package figure

import (
	"time"

	"tuios-agent-floor/internal/agent"
)

// steamWindow is how long a fetched cup steams (floor/mod.rs:319
// STEAM_WINDOW_SECS), and how long a carrier keeps its stamp before a new trip
// restamps it.
const steamWindow = 120 * time.Second

// Coffee is the office's cups: each agent that fetched one, and when. A key means
// a cup on its desk. One per office, so that a cup survives a switch of floor
// (floor/mod.rs:307-313 CoffeeState).
type Coffee struct {
	fetched map[agent.ID]time.Time
}

// NewCoffee is an office with no cups.
func NewCoffee() *Coffee { return &Coffee{fetched: map[agent.ID]time.Time{}} }

// Record stamps each of ids that has no cup with now. One that has keeps its
// stamp, unless a whole steamWindow has passed since it, when it fetched another;
// a clock set back keeps it too (floor/mod.rs:338-358 record).
func (c *Coffee) Record(ids []agent.ID, now time.Time) {
	for _, id := range ids {
		stamp, has := c.fetched[id]
		if !has || now.Sub(stamp) >= steamWindow {
			c.fetched[id] = now
		}
	}
}

// Evict drops the cups of agents that are no longer in agents; nil drops all
// (floor/mod.rs:332-336 evict_missing).
func (c *Coffee) Evict(agents *agent.Scene) {
	for id := range c.fetched {
		if agents == nil || agents.Agents[id] == nil {
			delete(c.fetched, id)
		}
	}
}

// Fetched is when id fetched its cup; false for one with none, and on a nil
// *Coffee.
func (c *Coffee) Fetched(id agent.ID) (time.Time, bool) {
	if c == nil {
		return time.Time{}, false
	}
	t, ok := c.fetched[id]
	return t, ok
}

// carrying is whether s, walking, is drawn with a cup: its pose says so, or it
// is leaving and has one. Core gives a leaver none, which holds no render-side
// state (sim/mod.rs:1077-1084).
func carrying(in *Input, s *agent.Slot, pose bool) bool {
	if pose {
		return true
	}
	if s.ExitingAt == nil {
		return false
	}
	_, ok := in.Coffee.Fetched(s.ID)
	return ok
}

// Carriers is every agent that in draws walking with a cup, in id order: those
// whose pose carries one, and leavers whose cup is recorded. These are the ones
// the cups of the next frame are recorded for (sim/mod.rs:1077-1084).
func Carriers(in *Input) []agent.ID {
	if in.Poses == nil {
		return nil
	}
	var out []agent.ID
	for _, s := range in.Agents.Sorted() {
		pose, ok := in.Poses[s.ID]
		if !ok || !pose.Walking {
			continue
		}
		if _, found := deskIndex(in.Scene, s); found && carrying(in, s, pose.Coffee) {
			out = append(out, s.ID)
		}
	}
	return out
}
