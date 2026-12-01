// Package room is the one thing a frame keeps of those before it: how lit a floor
// is. Nothing here reads a clock, and no clock it is given, set back or gone for
// hours, leaves a floor waiting for it: what has passed since the last frame is
// all that counts, and that is never less than nothing.
package room

import (
	"math"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/world"
)

// landed is how near its target the ease lands on it: under one step of an 8-bit
// channel.
const landed float32 = 1.0 / math.MaxUint8

// State is one floor's light between its frames. The zero State is of a floor not
// drawn yet, which is lit. One goroutine uses it at a time.
type State struct {
	vacancy vacancy
}

// Step is the floor's light in the frame of now: the level of its lamps. occupied
// is whether anyone is on it: one walking out keeps it lit. lit is the theme's
// light, whose lamps a vacant floor dims: the frame's theme's, for reading only.
func (s *State) Step(lit *world.Light, occupied bool, now time.Time) float32 {
	return s.vacancy.tick(lit.Falloff, !occupied, now)
}

// Settled is the light of a floor that has long been as it is, which a still image
// shows: it has no time to fade in. lit is the theme's light, as Step takes it.
func Settled(lit *world.Light, occupied bool, t clock.Timing) float32 {
	var s State
	if !occupied {
		s.vacancy.snap(lit.Falloff)
	}
	return s.Step(lit, occupied, t.Now)
}

// vacancy is how lit a floor is by whether anyone is on it: a vacant one holds full
// light for its debounce, then eases toward its theme's least level; a refilled one
// eases back up at once. It counts what is left of the debounce, not the instant it
// ends at, which a clock set back would put off.
type vacancy struct {
	// drawn is whether the floor was drawn before; until then it is lit.
	drawn bool
	// last is the instant of the frame before.
	last  time.Time
	level float32
	// vacant is whether nobody was on the floor then, and wait how much of its
	// debounce was left.
	vacant bool
	wait   time.Duration
}

// dimmed is whether the floor is judged vacant: its debounce has run out.
func (v *vacancy) dimmed() bool { return v.vacant && v.wait == 0 }

// snap makes the floor one that was vacant long ago and not drawn since, under
// lit.
func (v *vacancy) snap(lit *world.Falloff) {
	*v = vacancy{drawn: true, level: lit.VacancyMinLevel, vacant: true}
}

// tick is the floor's level in the frame of now, under lit. Each ease starts at
// the instant its target changed, not at the floor's last frame before it: a
// vacant floor's as its debounce ends, a refilled one's in the frame that sees it
// full.
func (v *vacancy) tick(lit *world.Falloff, vacant bool, now time.Time) float32 {
	var step time.Duration
	if v.drawn {
		step = max(now.Sub(v.last), 0)
	} else {
		v.drawn, v.level = true, 1
	}
	v.last = now
	switch {
	case vacant && !v.vacant:
		v.wait = time.Duration(lit.VacancyDebounceMS) * time.Millisecond
	case vacant && step >= v.wait:
		step -= v.wait
		v.wait = 0
	case vacant:
		v.wait -= step
	case v.vacant && step > refillGap(lit):
		// A floor not painted for longer than its ease takes has nothing to
		// ease up from: it is lit at once.
		v.level = 1
	case v.vacant:
		step = 0
	}
	v.vacant = vacant
	target := float32(1)
	if v.dimmed() {
		target = lit.VacancyMinLevel
	}
	v.level = ease(v.level, target, step, lit.VacancyEaseTauMS)
	return v.level
}

// refillGap is how long a vacant floor may go unpainted and still ease its light
// up from where it was on a refill: as long as a refill's ease takes to land.
func refillGap(lit *world.Falloff) time.Duration {
	return time.Duration(float64(2*lit.VacancyEaseTauMS) * float64(time.Millisecond))
}

// ease is level after step of its exponential ease toward target, of time
// constant tauMS, on which it ends rather than step a stray channel forever.
func ease(level, target float32, step time.Duration, tauMS float32) float32 {
	ms := float32(step.Milliseconds())
	alpha := 1 - float32(math.Exp(float64(-ms/tauMS)))
	level += float32((target - level) * alpha)
	if d := target - level; d < landed && d > -landed {
		return target
	}
	return level
}
