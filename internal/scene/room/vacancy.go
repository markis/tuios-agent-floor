// Package room is the one thing a frame keeps of those before it: how lit a floor
// is, and how far its neon sign has faded into the mood of who is on it. Nothing
// here reads a clock, and no clock it is given, set back or gone for hours, leaves
// a floor waiting for it: what has passed since the last frame is all that counts,
// and that is never less than nothing.
package room

import (
	"math"
	"time"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/tally"
	"tuios-office/internal/scene/world"
)

const (
	// minLevel is what a vacant floor dims to, never to black.
	minLevel float32 = 0.10
	// debounce is how long a vacant floor holds its light before it fades, so that
	// agents gone for a moment between transcripts don't make it flicker.
	debounce = 5000 * time.Millisecond
	// easeTauMS is the time constant of the light's exponential ease.
	easeTauMS float32 = 800
	// landed is how near its target the ease lands on it: under one step of an 8-bit
	// channel.
	landed float32 = 1.0 / math.MaxUint8
)

// State is one floor's light between its frames. The zero State is of a floor not
// drawn yet, which is lit. One goroutine uses it at a time.
type State struct {
	vacancy vacancy
	sign    neon
}

// Step is the floor's light in the frame of now: the level of its lamps, and its
// sign's. counts are who is on it, and occupied is whether anyone is: one walking
// out keeps it lit, though not its sign's mood. Of t it goes by the beat, which the
// sign's stutter steps on; both fades go by now, on every tier of motion alike.
// Its first three are the theme's sign, its light (whose lamps a vacant floor
// dims) and which of its live signals the floor shows: the frame's theme's, for
// reading only, and not read yet (the themes plan's Tasks 8a and 8c read them).
func (s *State) Step(
	_ *world.Sign, _ *world.Light, _ *world.Signals, counts tally.Counts, occupied bool, t clock.Timing, now time.Time,
) (float32, light.NeonLevels) {
	level := s.vacancy.tick(!occupied, now)
	// The room's verdict, not its level, which trails it by the length of its ease.
	return level, s.sign.tick(tally.MoodOf(counts), s.vacancy.dimmed(), t.Beat, now)
}

// Settled is the light of a floor that has long been as it is, which a still image
// shows: it has no time to fade in. Its sign never stutters, since one frame would
// hold the catch for good. sign, lit and signals are the theme's, as Step takes
// them.
func Settled(
	sign *world.Sign, lit *world.Light, signals *world.Signals, counts tally.Counts, occupied bool, t clock.Timing,
) (float32, light.NeonLevels) {
	var s State
	if !occupied {
		s.vacancy.snap()
	}
	return s.Step(sign, lit, signals, counts, occupied, t, t.Now)
}

// vacancy is how lit a floor is by whether anyone is on it: a vacant one holds full
// light for its debounce, then eases toward minLevel; a refilled one eases back up
// at once. It counts what is left of the debounce, not the instant it ends at,
// which a clock set back would put off.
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

// snap makes the floor one that was vacant long ago and not drawn since.
func (v *vacancy) snap() { *v = vacancy{drawn: true, level: minLevel, vacant: true} }

// tick is the floor's level in the frame of now. Each ease starts at the instant
// its target changed, not at the floor's last frame before it: a vacant floor's as
// its debounce ends, a refilled one's in the frame that sees it full. A floor that
// was not drawn for longer than its sign's fade has nothing to ease up from, and is
// lit at once, as its sign is.
func (v *vacancy) tick(vacant bool, now time.Time) float32 {
	var step time.Duration
	if v.drawn {
		step = max(now.Sub(v.last), 0)
	} else {
		v.drawn, v.level = true, 1
	}
	v.last = now
	switch {
	case vacant && !v.vacant:
		v.wait = debounce
	case vacant && step >= v.wait:
		step -= v.wait
		v.wait = 0
	case vacant:
		v.wait -= step
	case v.vacant && step.Milliseconds() > fadeMS:
		v.level = 1
	case v.vacant:
		step = 0
	}
	v.vacant = vacant
	target := float32(1)
	if v.dimmed() {
		target = minLevel
	}
	v.level = ease(v.level, target, step)
	return v.level
}

// ease is level after step of its exponential ease toward target, on which it ends
// rather than step a stray channel forever.
func ease(level, target float32, step time.Duration) float32 {
	ms := float32(step.Milliseconds())
	alpha := 1 - float32(math.Exp(float64(-ms/easeTauMS)))
	level += float32((target - level) * alpha)
	if d := target - level; d < landed && d > -landed {
		return target
	}
	return level
}
