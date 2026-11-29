package walk

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
	"tuios-agent-floor/internal/scene/route"
)

// Rest is where a pose that is not walking rests.
type Rest uint8

const (
	// AtDesk is seated at the agent's desk; the zero.
	AtDesk Rest = iota
	// AtWaypoint is at the layout's Waypoints[Pose.Waypoint].
	AtWaypoint
	// AtSpot is standing at Pose.Spot, an aimless amble's end.
	AtSpot
)

// Pose is where one agent is this frame: walking on Segment, carrying a coffee
// when Coffee; else resting at its desk, at waypoint Waypoint (an index into
// the layout's Waypoints) or standing at Spot. The zero Pose is seated at its
// desk.
type Pose struct {
	Walking  bool
	Segment  physics.Segment
	Coffee   bool
	Rest     Rest
	Waypoint int
	Spot     layout.Point
}

// Frame is every pose of one Step. An agent with no pose (no desk, a desk the
// layout lacks, walked out) is absent.
type Frame struct {
	Poses map[agent.ID]Pose
	// Door is the elevator door's frame: 0 shut, 1 half, 2 open.
	Door int
}

// leg is one frozen walk: when it started, its timing profile and where it
// began (walk/mod.rs:58-65 WalkLeg).
type leg struct {
	startedAt time.Time
	profile   physics.Profile
	from      layout.Point
}

// state is one agent's walks on a floor: the entry, the exit, and this frame's
// route, nil on a frame that is not walking (walk/mod.rs:147-173 WalkState).
type state struct {
	entry *leg
	exit  *leg
	// snapBack is the hurried walk home from where the last state change found
	// the agent, armed once per state change (walk/mod.rs WalkState.snap_back).
	snapBack *leg
	// wander is the idle wander cycle (walk/mod.rs:122-143 WanderState).
	wander wanderState
	path   []layout.Point
}

// Floor is one floor's walk state: its router, where each agent was last drawn
// walking, and each agent's walks (floor/mod.rs:144-176).
type Floor struct {
	router  route.Router
	laid    *layout.Scene
	history map[agent.ID]layout.Point
	walks   map[agent.ID]*state
	// doorMaxMS is the longest walk in flight at the last step: the window an
	// arrival holds the door for (floor/mod.rs:144-176 door_anim_max_ms).
	doorMaxMS uint64
}

// NewFloor is a floor routing with r.
func NewFloor(r route.Router) *Floor {
	return &Floor{
		router:  r,
		history: map[agent.ID]layout.Point{},
		walks:   map[agent.ID]*state{},
	}
}

// Step is every pose of agents at now on layout s, in agents.Sorted order. A
// layout other than the last stepped (the first included) starts the router,
// the history and every walk afresh (floor/mod.rs:236-268); the walk state of
// an agent no longer in agents is dropped (floor/mod.rs:270-277).
func (f *Floor) Step(s *layout.Scene, agents *agent.Scene, now time.Time, m clock.Motion) Frame {
	if s != f.laid {
		f.router.NewLayout(s.Lane)
		f.laid = s
		clear(f.history)
		clear(f.walks)
		f.doorMaxMS = 0
	}
	for id := range f.walks {
		if _, ok := agents.Agents[id]; !ok {
			delete(f.walks, id)
		}
	}
	for id := range f.history {
		if _, ok := agents.Agents[id]; !ok {
			delete(f.history, id)
		}
	}
	frame := Frame{Poses: map[agent.ID]Pose{}}
	p := planner{router: f.router, motion: m}
	for _, sl := range agents.Sorted() {
		if pose, ok := f.derive(sl, now, s, p); ok {
			frame.Poses[sl.ID] = pose
		}
	}
	// The door reads the clamp as the last step left it, then the clamp is
	// recomputed (floor/mod.rs:747, 364-372).
	frame.Door = f.doorFrame(agents, now)
	f.recomputeDoorMax(now)
	return frame
}
