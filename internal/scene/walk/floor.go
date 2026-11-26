package walk

import (
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/physics"
	"tuios-office/internal/scene/route"
)

// Pose is where one agent is this frame: walking on Segment, else seated at
// its desk.
type Pose struct {
	Walking bool
	Segment physics.Segment
}

// Frame is every pose of one Step. An agent with no pose (no desk, a desk the
// layout lacks, walked out) is absent.
type Frame struct {
	Poses map[agent.ID]Pose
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
	exit  *leg //nolint:unused // the exit walk's leg, read by Task 5
	path  []layout.Point
}

// Floor is one floor's walk state: its router, where each agent was last drawn
// walking, and each agent's walks (floor/mod.rs:144-176).
type Floor struct {
	router  route.Router
	laid    *layout.Scene
	history map[agent.ID]layout.Point
	walks   map[agent.ID]*state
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
		f.router.NewLayout(s.Corridor)
		f.laid = s
		clear(f.history)
		clear(f.walks)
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
	return frame
}
