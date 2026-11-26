package walk

import (
	"slices"
	"time"

	"tuios-office/internal/agent"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/physics"
)

// legPose is where a leg stands: its ends and how far along it is
// (pose/mod.rs LegPose).
type legPose struct {
	from, to layout.Point
	progress physics.LegProgress
}

// homeDesk is sl's desk on s, leavers included; false when it holds none or
// the layout has no such desk (layout home_desk_of).
func homeDesk(s *layout.Scene, sl *agent.Slot) (layout.HomeDesk, bool) {
	if sl.Desk == nil || sl.Desk.Index < 0 || sl.Desk.Index >= len(s.HomeDesks) {
		return layout.HomeDesk{}, false
	}
	return s.HomeDesks[sl.Desk.Index], true
}

// derive is sl's pose, recording where it is drawn walking and forgetting it
// otherwise (pose/mod.rs:235-249 derive_with_routing).
func (f *Floor) derive(sl *agent.Slot, now time.Time, s *layout.Scene, p planner) (Pose, bool) {
	// Only routeWalkingPose records a route, so a frame that is not walking
	// leaves none.
	if st := f.walks[sl.ID]; st != nil {
		st.path = nil
	}
	desk, ok := homeDesk(s, sl)
	if !ok || sl.ExitingAt != nil {
		return Pose{}, false
	}
	pose, drawn, walking := f.entryPose(sl, now, s, desk, p)
	if walking {
		f.history[sl.ID] = drawn
	} else {
		delete(f.history, sl.ID)
	}
	return pose, true
}

// entryPose is the entry walk of an agent holding desk, or its seat once the
// walk is over (pose/mod.rs:353-416). The walk is armed once, within the entry
// window, and runs to its end by physics.
func (f *Floor) entryPose(sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner) (Pose, layout.Point, bool) {
	approach, chair := deskLegEndpoint(desk, s)
	st := settle{end: chair}
	w := f.walks[sl.ID]
	if w == nil || w.entry == nil {
		if started, ok := arriving(sl, now); ok {
			if w == nil {
				w = &state{}
				f.walks[sl.ID] = w
			}
			door := s.DoorThreshold
			w.entry = &leg{
				startedAt: started,
				profile: p.snapshotLegProfile(s.Walkable, sl.ID, legPlan{
					from: door, to: approach, settle: st, intent: physics.Entry,
				}),
				from: door,
			}
		}
	}
	if w != nil && w.entry != nil {
		elapsed := elapsedMS(now, w.entry.startedAt)
		if !physics.WalkArrived(&w.entry.profile, elapsed) {
			pose, at := f.routeWalkingPose(sl.ID, s, legPose{
				from:     w.entry.from,
				to:       approach,
				progress: physics.WalkProgress(&w.entry.profile, elapsed),
			}, st)
			return pose, at, true
		}
	}
	return Pose{}, layout.Point{}, false
}

// routeWalkingPose is the walking pose of lp, drawn along the routed polyline
// with the settle seats on its ends; it records the route and returns where
// the walker stands (pose/mod.rs:629-674 route_walking_pose).
func (f *Floor) routeWalkingPose(id agent.ID, s *layout.Scene, lp legPose, st settle) (Pose, layout.Point) {
	path := routeJittered(f.router, s.Walkable, id, lp.from, lp.to)
	// The route is the router's, possibly cached: copy before inserting.
	path = slices.Clone(path)
	if st.end != nil && (len(path) == 0 || path[len(path)-1] != *st.end) {
		path = append(path, *st.end)
	}
	if st.start != nil && (len(path) == 0 || path[0] != *st.start) {
		path = slices.Insert(path, 0, *st.start)
	}
	var seg physics.Segment
	if len(path) <= 2 {
		seg = physics.Straight(lp.from, lp.to, lp.progress)
	} else {
		seg = physics.OnRoute(path, lp.progress)
	}
	w := f.walks[id]
	if w == nil {
		w = &state{}
		f.walks[id] = w
	}
	w.path = path
	at := seg.At()
	return Pose{Walking: true, Segment: seg}, at
}
