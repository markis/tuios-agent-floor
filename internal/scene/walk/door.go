package walk

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/physics"
)

// doorTransitionMS is how long the elevator's open and close ramps take
// (sim/anchors.rs:178-181 DOOR_TRANSITION_MS).
const doorTransitionMS = 200

// doorAt is the door frame (0 shut, 1 half, 2 open) elapsedMS into a window of
// totalMS: half then open as it opens, half then shut as it closes
// (sim/anchors.rs:260-279 door_at).
func doorAt(elapsedMS, totalMS uint64) int {
	switch {
	case elapsedMS < doorTransitionMS/2:
		return 1
	case elapsedMS < doorTransitionMS:
		return 2
	case elapsedMS+doorTransitionMS > totalMS:
		if totalMS-min(elapsedMS, totalMS) < doorTransitionMS/2 {
			return 0
		}
		return 1
	}
	return 2
}

// walksTheDoor reports whether the leg of st an agent walks, the exit when
// exiting, else the entry, took its time: no state yet counts, an instant leg
// walks through no door (sim/mod.rs:420-425; walk/mod.rs:212-218
// walks_the_door).
func (st *state) walksTheDoor(exiting bool) bool {
	lg := st.entry
	if exiting {
		lg = st.exit
	}
	return lg == nil || !lg.profile.IsInstant()
}

// doorFrame is the door at now: the most open any walker through it needs, as
// the clamp stood before this step (sim/anchors.rs:183-199, 225-258
// compute_door_frame_idx, door_windows). A window runs while 0 <= elapsed <
// total.
func (f *Floor) doorFrame(agents *agent.Scene, now time.Time) int {
	entryMS := uint64(entryAnimationMS)
	if f.doorMaxMS > 0 {
		entryMS = f.doorMaxMS
	}
	exitMS := uint64(agent.ExitGrace / time.Millisecond)
	frame := 0
	window := func(opened *time.Time, total uint64) {
		if opened == nil || now.Before(*opened) {
			return
		}
		if e := elapsedMS(now, *opened); e < total {
			frame = max(frame, doorAt(e, total))
		}
	}
	for _, sl := range agents.Sorted() {
		if st := f.walks[sl.ID]; st != nil && !st.walksTheDoor(sl.ExitingAt != nil) {
			continue
		}
		if sl.ExitingAt == nil {
			window(sl.ArrivedAt, entryMS)
		}
		window(sl.ExitingAt, exitMS)
	}
	return frame
}

// recomputeDoorMax sets the clamp to the longest duration and pause of a leg
// still in flight at now, raw elapsed, an arrived leg counting 0
// (floor/mod.rs:279-304 recompute_door_anim_max_ms).
func (f *Floor) recomputeDoorMax(now time.Time) {
	inFlight := func(lg *leg) uint64 {
		if lg == nil || physics.WalkArrived(&lg.profile, elapsedMS(now, lg.startedAt)) {
			return 0
		}
		return lg.profile.DurationMS + lg.profile.PauseMS
	}
	f.doorMaxMS = 0
	for _, st := range f.walks {
		f.doorMaxMS = max(f.doorMaxMS, inFlight(st.entry), inFlight(st.exit))
	}
}
