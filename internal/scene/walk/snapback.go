package walk

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
)

const (
	// snapBackMS is the arm window: a snap-back is armed only within this long
	// of the state change; it is not a render cap (pose/mod.rs:129
	// SNAP_BACK_MS).
	snapBackMS = 900
	// snapBackMinDist is the manhattan distance from the chair below which the
	// teleport back is invisible (pose/mod.rs:132 SNAP_BACK_MIN_DIST).
	snapBackMinDist = 8
)

// releaseClaim lets go of the exclusive spot a Running or RequiresAction agent
// last wandered to, else its frozen target blocks that spot for the whole
// burst (pose/mod.rs:473-477).
func (f *Floor) releaseClaim(id agent.ID) {
	if st := f.walks[id]; st != nil {
		st.wander.target.named, st.wander.target.seat = false, nil
	}
}

// snapBack is the hurried walk of an agent called back to its desk from where
// it was drawn when its state changed: the pose, where it is drawn and true
// while it walks (pose/mod.rs:478-559). The leg is armed once per state change,
// keyed on StateStartedAt, from the frozen origin.
func (f *Floor) snapBack(
	sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner,
) (Pose, layout.Point, bool) {
	st := f.walks[sl.ID]
	if st == nil {
		st = &state{}
		f.walks[sl.ID] = st
	}
	approach, chair := deskLegEndpoint(desk, s)
	// Armed once per transition: each derive records the advancing walker, so
	// re-checking the gate sees a closer origin and drops the walk midway.
	if st.snapBack == nil || !st.snapBack.startedAt.Equal(sl.StateStartedAt) {
		st.snapBack = nil
		prev, ok := f.history[sl.ID]
		if ok && elapsedMS(now, sl.StateStartedAt) < snapBackMS {
			// To the chair, not the desk origin: the chair is offset, so a
			// desk-origin gate re-fires forever once the agent settles on it.
			seat := layout.DeskWalkAnchorFacing(s.Pack(), desk.At, desk.Facing, s.Inner)
			if abs(prev.X-seat.X)+abs(prev.Y-seat.Y) >= snapBackMinDist {
				st.snapBack = &leg{
					startedAt: sl.StateStartedAt,
					profile: p.snapshotLegProfile(s.Walkable, sl.ID, legPlan{
						from: prev, to: approach, settle: settle{end: chair}, intent: physics.SnapBack,
					}),
					from: prev,
				}
			}
		}
	}
	lg := st.snapBack
	if lg == nil {
		return Pose{}, layout.Point{}, false
	}
	elapsed := elapsedMS(now, lg.startedAt)
	if physics.WalkArrived(&lg.profile, elapsed) {
		st.snapBack = nil
		return Pose{}, layout.Point{}, false
	}
	// Pure physics, no compression; from is the frozen origin, not the history,
	// which creeps deskward as the walker advances.
	pose, at := f.routeWalkingPose(sl.ID, s, legPose{
		from: lg.from, to: approach, progress: physics.WalkProgress(&lg.profile, elapsed),
	}, settle{end: chair})
	return pose, at, true
}

// abs is |n|.
func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}
