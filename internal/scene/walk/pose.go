package walk

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
)

// legPose is where a leg stands: its ends and how far along it is
// (pose/mod.rs LegPose).
type legPose struct {
	from, to layout.Point
	progress physics.LegProgress
	coffee   bool
}

// homeDesk is sl's desk on s, leavers included; false when it holds none or
// the layout has no such desk (layout home_desk_of).
func homeDesk(s *layout.Scene, sl *agent.Slot) (layout.HomeDesk, bool) {
	if sl.Desk == nil || sl.Desk.Index < 0 || sl.Desk.Index >= len(s.HomeDesks) {
		return layout.HomeDesk{}, false
	}
	return s.HomeDesks[sl.Desk.Index], true
}

// derive is sl's pose, recording where it is drawn and forgetting it when it
// is drawn nowhere in particular (pose/mod.rs:235-249 derive_with_routing). A
// frame with no pose leaves the history as it was.
func (f *Floor) derive(sl *agent.Slot, now time.Time, s *layout.Scene, p planner) (Pose, bool) {
	// Only routeWalkingPose records a route, so a frame that is not walking
	// leaves none.
	if st := f.walks[sl.ID]; st != nil {
		st.path = nil
	}
	pose, drawn, ok := f.routedPose(sl, now, s, p)
	if !ok {
		return Pose{}, false
	}
	if drawn != nil {
		f.history[sl.ID] = *drawn
	} else {
		delete(f.history, sl.ID)
	}
	return pose, true
}

// routedPose is sl's pose and where it is drawn when that is walking or at a
// waypoint (nil forgets the history); false is no pose (pose/mod.rs:254-260
// routed_pose). The exit outranks the canceled walkout, which outranks the
// entry, which outranks the state (pose/mod.rs:262-419).
func (f *Floor) routedPose(sl *agent.Slot, now time.Time, s *layout.Scene, p planner) (Pose, *layout.Point, bool) {
	desk, ok := homeDesk(s, sl)
	if !ok {
		return Pose{}, nil, false
	}
	if sl.ExitingAt != nil {
		pose, drawn, walking := f.exitPose(sl, *sl.ExitingAt, now, s, desk, p)
		if !walking {
			return Pose{}, nil, false
		}
		return pose, &drawn, true
	}
	var live *layout.Point
	if h, ok := f.history[sl.ID]; ok {
		live = &h
	}
	reFrom, reEnter := takeCancelledWalkout(f.walks[sl.ID], now, s.DoorThreshold, live)
	if pose, drawn, walking := f.entryPose(sl, now, s, desk, p, reFrom, reEnter); walking {
		return pose, &drawn, true
	}
	if sl.State.Kind != agent.ActivityIdle {
		// Called to work: release the claimed seat, then hurry home from where
		// it is drawn, or sit (pose/mod.rs:414-419, 473-559).
		f.releaseClaim(sl.ID)
		if pose, drawn, walking := f.snapBack(sl, now, s, desk, p); walking {
			return pose, &drawn, true
		}
		return Pose{}, nil, true
	}
	return f.wanderPose(sl, now, s, desk, p)
}

// wanderPose is the pose of an idle agent's wander this frame (pose/mod.rs:420-468).
func (f *Floor) wanderPose(sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner) (Pose, *layout.Point, bool) {
	wf := f.advanceWander(sl, now, s, desk, p)
	t := wf.target
	switch wf.phase {
	case phaseOut:
		from, chair := deskLegEndpoint(desk, s)
		pose, at := f.routeWalkingPose(sl.ID, s, legPose{from: from, to: t.dest, progress: wf.progress},
			settle{start: chair, end: t.seat})
		return pose, &at, true
	case phaseThere:
		drawn := t.dest
		if t.seat != nil {
			drawn = *t.seat
		}
		if t.named {
			return Pose{Rest: AtWaypoint, Waypoint: t.waypoint}, &drawn, true
		}
		return Pose{Rest: AtSpot, Spot: t.dest}, &drawn, true
	case phaseBack:
		to, chair := deskLegEndpoint(desk, s)
		pose, at := f.routeWalkingPose(sl.ID, s, legPose{
			from: t.dest, to: to, progress: wf.progress, coffee: t.carriesCoffee(),
		}, settle{start: t.seat, end: chair})
		return pose, &at, true
	case phaseSeated:
	}
	return Pose{}, nil, true
}

// takeCancelledWalkout takes the exit leg a staying agent still holds and
// drops its entry; it says where the entry re-arms from: the door when the
// compressed exit had arrived or nothing was drawn, else the live point
// (pose/mod.rs:175-207).
func takeCancelledWalkout(st *state, now time.Time, door layout.Point, live *layout.Point) (layout.Point, bool) {
	if st == nil || st.exit == nil {
		return layout.Point{}, false
	}
	lg := st.exit
	st.exit, st.entry = nil, nil
	if physics.WalkArrived(&lg.profile, exitElapsedMS(&lg.profile, elapsedMS(now, lg.startedAt))) || live == nil {
		return door, true
	}
	return *live, true
}

// exitPose is the exit walk of a leaver holding desk: armed once, on first
// sight of exitingAt, then walked on the compressed clock until it arrives
// (pose/mod.rs:262-342).
func (f *Floor) exitPose(
	sl *agent.Slot, exitingAt, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner,
) (Pose, layout.Point, bool) {
	chair := layout.DeskWalkAnchorFacing(s.Pack(), desk.At, desk.Facing, s.Inner)
	// endpoints is the leg's route start and the chair to rise off, rebuilt
	// from the stored origin so they match the snapshotted profile.
	endpoints := func(from layout.Point) (layout.Point, settle) {
		if from == chair {
			approach, seat := deskLegEndpoint(desk, s)
			return approach, settle{start: seat}
		}
		return from, settle{}
	}
	w := f.walks[sl.ID]
	if w == nil {
		w = &state{}
		f.walks[sl.ID] = w
	}
	if w.exit == nil {
		from, ok := f.history[sl.ID]
		if !ok {
			from = chair
		}
		routeFrom, st := endpoints(from)
		w.exit = &leg{
			startedAt: exitingAt,
			profile: p.snapshotLegProfile(s.Walkable, sl.ID, legPlan{
				from: routeFrom, to: s.DoorThreshold, settle: st, intent: physics.Exit,
			}),
			from: from,
		}
	}
	eff := exitElapsedMS(&w.exit.profile, elapsedMS(now, w.exit.startedAt))
	if physics.WalkArrived(&w.exit.profile, eff) {
		return Pose{}, layout.Point{}, false
	}
	routeFrom, st := endpoints(w.exit.from)
	pose, at := f.routeWalkingPose(sl.ID, s, legPose{
		from:     routeFrom,
		to:       s.DoorThreshold,
		progress: physics.WalkProgress(&w.exit.profile, eff),
	}, st)
	return pose, at, true
}

// entryPose is the entry walk of an agent holding desk, or its seat once the
// walk is over (pose/mod.rs:353-416); reEnter re-arms it now, from reFrom
// (pose/mod.rs:359-367). The walk is armed once, within the entry
// window, and runs to its end by physics.
func (f *Floor) entryPose(
	sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner, reFrom layout.Point, reEnter bool,
) (Pose, layout.Point, bool) {
	approach, chair := deskLegEndpoint(desk, s)
	st := settle{end: chair}
	w := f.walks[sl.ID]
	if w == nil || w.entry == nil {
		started, ok := arriving(sl, now)
		from := s.DoorThreshold
		if reEnter {
			started, ok, from = now, true, reFrom
		}
		if ok {
			if w == nil {
				w = &state{}
				f.walks[sl.ID] = w
			}
			w.entry = &leg{
				startedAt: started,
				profile: p.snapshotLegProfile(s.Walkable, sl.ID, legPlan{
					from: from, to: approach, settle: st, intent: physics.Entry,
				}),
				from: from,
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
	routed := routeJittered(f.router, s.Walkable, id, lp.from, lp.to)
	// The route is the router's, possibly cached: build the one copy with room
	// for both settles. The end counts against the route's last point, the
	// start against the first point once the end is in.
	path := make([]layout.Point, 0, len(routed)+2)
	first, haveFirst := layout.Point{}, len(routed) > 0
	if haveFirst {
		first = routed[0]
	}
	addEnd := st.end != nil && (len(routed) == 0 || routed[len(routed)-1] != *st.end)
	if !haveFirst && addEnd {
		first, haveFirst = *st.end, true
	}
	if st.start != nil && (!haveFirst || first != *st.start) {
		path = append(path, *st.start)
	}
	path = append(path, routed...)
	if addEnd {
		path = append(path, *st.end)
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
	return Pose{Walking: true, Segment: seg, Coffee: lp.coffee}, at
}
