package walk

import (
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/physics"
)

// phase is where an agent is in its wander cycle (walk/mod.rs:23-35
// WanderPhase).
type phase uint8

const (
	// phaseSeated is sitting at the desk between trips.
	phaseSeated phase = iota
	// phaseOut is walking from the desk to the target.
	phaseOut
	// phaseThere is the dwell at the target.
	phaseThere
	// phaseBack is walking from the target to the desk.
	phaseBack
)

// wanderState is one agent's wander cycle (walk/mod.rs:122-143 WanderState).
// profile is the way out's in phaseOut, the way back's (untimed) in phaseThere
// and the way back's (timed) in phaseBack. The zero value is the reference's
// default (walk/mod.rs:186-209): cycle 0, seated, both instants unset.
type wanderState struct {
	cycle          uint64
	phase          phase
	profile        physics.Profile
	phaseStartedAt time.Time
	target         target
	lastAdvancedAt time.Time
}

// wanderFrame is what one advance resolves: the phase, its walk progress
// (physics.LegZero outside the walks) and the trip's target
// (walk/mod.rs:410-424 WanderFrame).
type wanderFrame struct {
	phase    phase
	progress physics.LegProgress
	target   target
}

// backProfile is the way back from t to desk's approach cell, untimed until the
// walk back sets off (walk/mod.rs:588-607 snapshot_back_profile).
func (p planner) backProfile(s *layout.Scene, id agent.ID, desk layout.HomeDesk, t target) physics.Profile {
	to, chair := deskLegEndpoint(desk, s)
	return p.routedProfile(s.Walkable, id, legPlan{
		from:   t.dest,
		to:     to,
		settle: settle{start: t.seat, end: chair},
		intent: physics.WanderBack,
	})
}

// spotClaims is the exclusive waypoints every OTHER agent on the floor is out
// on a trip to (walk/mod.rs:475-488 spot_claims). Gating on phase rather than
// on the target and its piece is the honest "is it out" signal: the bootstrap
// re-seats an agent without touching its target.
func (f *Floor) spotClaims(exclude agent.ID) spotClaims {
	var claims spotClaims
	for id, st := range f.walks {
		if id == exclude || st.wander.phase == phaseSeated {
			continue
		}
		if t := st.wander.target; t.named && t.piece.Exclusive {
			claims.claim(t.waypoint)
		}
	}
	return claims
}

// millis is d whole milliseconds as a duration.
func millis(d uint64) time.Duration { return time.Duration(d) * time.Millisecond } //nolint:gosec // dwells are small

// wanderCtx is what one advance steps a wanderState with.
type wanderCtx struct {
	id      agent.ID
	s       *layout.Scene
	desk    layout.HomeDesk
	p       planner
	claimed spotClaims
	may     bool
	elapsed uint64
}

// sitDown ends the cycle after a walk back of total ms (walk/mod.rs:455-462);
// the target's dest is kept.
func (w *wanderState) sitDown(total uint64) {
	w.cycle++
	w.target.named, w.target.seat = false, nil
	w.phase = phaseSeated
	w.phaseStartedAt = w.phaseStartedAt.Add(millis(total))
}

// stepSeated is walk/mod.rs:334-366.
func (w *wanderState) stepSeated(c *wanderCtx) {
	seatedDur := seatedDwellMS(c.s.Pack(), c.id)
	if !c.may || c.elapsed < seatedDur {
		return
	}
	if c.p.motion == clock.Still || !takesTrip(c.id, w.cycle) || len(c.s.Waypoints) == 0 {
		w.cycle++
	} else {
		w.target = resolveWanderTarget(c.id, w.cycle, c.s, c.desk, c.claimed)
		from, chair := deskLegEndpoint(c.desk, c.s)
		w.profile = c.p.snapshotLegProfile(c.s.Walkable, c.id, legPlan{
			from:   from,
			to:     w.target.dest,
			settle: settle{start: chair, end: w.target.seat},
			intent: physics.WanderOut,
		})
		w.phase = phaseOut
	}
	w.phaseStartedAt = w.phaseStartedAt.Add(millis(seatedDur))
}

// stepOut is walk/mod.rs:368-378.
func (w *wanderState) stepOut(c *wanderCtx) physics.LegProgress {
	progress := physics.WalkProgress(&w.profile, c.elapsed)
	if !c.may || !physics.WalkArrived(&w.profile, c.elapsed) {
		return progress
	}
	total := w.profile.DurationMS + w.profile.PauseMS
	w.profile = c.p.backProfile(c.s, c.id, c.desk, w.target)
	w.phase = phaseThere
	w.phaseStartedAt = w.phaseStartedAt.Add(millis(total))
	return physics.LegZero
}

// stepThere is walk/mod.rs:380-391.
func (w *wanderState) stepThere(c *wanderCtx) {
	dwellDur := uint64(wanderDwellEstMS)
	if w.target.named {
		dwellDur = dwellMS(w.target.piece, c.id)
	}
	if !c.may || c.elapsed < dwellDur {
		return
	}
	w.phaseStartedAt = w.phaseStartedAt.Add(millis(dwellDur))
	w.profile = c.p.timed(w.profile)
	if physics.WalkArrived(&w.profile, 0) {
		w.sitDown(0)
	} else {
		w.phase = phaseBack
	}
}

// stepBack is walk/mod.rs:393-401.
func (w *wanderState) stepBack(c *wanderCtx) physics.LegProgress {
	progress := physics.WalkProgress(&w.profile, c.elapsed)
	if !c.may || !physics.WalkArrived(&w.profile, c.elapsed) {
		return progress
	}
	w.sitDown(w.profile.DurationMS + w.profile.PauseMS)
	return physics.LegZero
}

// advanceWander advances sl's wander by one frame (walk/mod.rs:258-424
// advance_wander). Transitions run only when now is past lastAdvancedAt, so a
// repeat call at the same now, or one on a backward clock, changes nothing.
func (f *Floor) advanceWander(sl *agent.Slot, now time.Time, s *layout.Scene, desk layout.HomeDesk, p planner) wanderFrame {
	id := sl.ID
	// Claims are taken before this agent's own state is touched.
	claimed := f.spotClaims(id)
	st := f.walks[id]
	if st == nil {
		st = &state{}
		f.walks[id] = st
	}
	w := &st.wander

	// Fresh: never advanced, or the slot re-entered Idle after another state
	// (walk/mod.rs:292, design Decision 3: a zero phaseStartedAt is fresh).
	fresh := w.phaseStartedAt.IsZero() || !w.phaseStartedAt.Add(time.Millisecond).After(sl.StateStartedAt)
	// Stale resume: advanced before, but longer ago than the gap, so its floor
	// was off screen or the clock frozen; the backward clock is not stale
	// (walk/mod.rs:303-307).
	stale := !w.lastAdvancedAt.IsZero() && elapsedMS(now, w.lastAdvancedAt) > staleResumeGapMS(id)
	if fresh || stale {
		// The phase clock restarts in Seated at now, never mid-cycle: anchoring
		// there rushed through expired legs one transition per frame
		// (walk/mod.rs:309-321). The target is left as it was.
		w.phase = phaseSeated
		w.cycle = elapsedMS(now, sl.StateStartedAt) / estWanderCycleMS(s.Pack(), id)
		w.phaseStartedAt = now
	}

	c := &wanderCtx{
		id: id, s: s, desk: desk, p: p, claimed: claimed,
		may:     now.After(w.lastAdvancedAt),
		elapsed: elapsedMS(now, w.phaseStartedAt),
	}
	progress := physics.LegZero
	switch w.phase {
	case phaseSeated:
		w.stepSeated(c)
	case phaseOut:
		progress = w.stepOut(c)
	case phaseThere:
		w.stepThere(c)
	case phaseBack:
		progress = w.stepBack(c)
	}
	if c.may {
		w.lastAdvancedAt = now
	}
	return wanderFrame{phase: w.phase, progress: progress, target: w.target}
}
