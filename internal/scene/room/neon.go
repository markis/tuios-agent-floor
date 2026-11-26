package room

import (
	"time"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/light"
	"tuios-office/internal/scene/tally"
)

const (
	// fadeMS is how long a sign takes into a new mood.
	fadeMS = 1_600
	fade   = fadeMS * time.Millisecond

	// stutterMS is a starved tube's stutter cycle.
	stutterMS = 5_000
	// shortestFlashMS is the shortest of stutterFlashesMS, which is the longest step
	// of loop time a flash can still be drawn across.
	shortestFlashMS = 125
)

// stutterFlashesMS are the flash windows inside one cycle, [start, end) ms, each on
// whole Full beats.
var stutterFlashesMS = [...][2]uint64{{1_875, 2_000}, {2_125, 2_250}, {2_375, 2_500}, {4_125, 4_250}}

// neon is how lit a floor's sign is: a new mood fades in. A sign with no recent
// light to fade from, on its first frame or after one longer ago than a fade, is at
// its mood at once. It counts how far it has faded, not the instant it began at,
// which a clock set back would have it begin again at.
type neon struct {
	// drawn is whether the sign was drawn before.
	drawn bool
	// last is the instant of the frame before, and lastMS the loop time of its beat.
	last   time.Time
	lastMS uint64
	// The sign is faded of the way through a fade, from and to these.
	from, to light.NeonLevels
	faded    time.Duration
}

// tick is the sign's light in the frame of now, on beat, of an office in mood. A
// room that is dimmed starves its sign whatever the mood, and nothing else does: a
// gap between transcripts, or the last agent still walking out of a lit room, can't
// drop it. A count that changes inside a mood changes nothing, and a mood that turns
// mid-fade fades from the light it meets.
func (n *neon) tick(mood tally.Mood, dimmed bool, beat clock.Beat, now time.Time) light.NeonLevels {
	to := levelsOf(mood, dimmed)
	since := max(now.Sub(n.last), 0)
	if !n.drawn || since.Milliseconds() > fadeMS {
		n.to, n.faded = to, fade
	} else {
		n.faded = min(n.faded+since, fade)
	}
	current := n.current()
	if n.to != to {
		n.from, n.to, n.faded = current, to, 0
	}
	// In loop time, which Calm paces slower than the wall clock, so that Calm plays
	// the stutter slower rather than never. A painter that steps further than a flash
	// would skip some and hold others: it gets the starved tube, steady.
	drawable := n.drawn && absDiff(beat.MS(), n.lastMS) <= shortestFlashMS
	n.drawn, n.last, n.lastMS = true, now, beat.MS()
	// Only a tube that has landed on starved stutters, not one coasting down.
	if current == light.NeonVacant && drawable && stutterFlash(beat) {
		return light.NeonFlash
	}
	return current
}

// levelsOf is the light of a sign of mood in a room that is dimmed or not.
func levelsOf(mood tally.Mood, dimmed bool) light.NeonLevels {
	if dimmed {
		return light.NeonVacant
	}
	switch mood.Kind {
	case tally.MoodAlert:
		return light.NeonAlert
	case tally.MoodRunning:
		return light.NeonRunning
	case tally.MoodCalm, tally.MoodEmpty:
	}
	return light.NeonCalm
}

// current is the sign's light as far as it has faded: its target exactly, once it
// has landed.
func (n *neon) current() light.NeonLevels {
	t := easeInOutCubic(float32(n.faded.Milliseconds()) / fadeMS)
	if t >= 1 {
		return n.to
	}
	return light.NeonLevels{
		Alert: n.from.Alert + float32((n.to.Alert-n.from.Alert)*t),
		Power: n.from.Power + float32((n.to.Power-n.from.Power)*t),
	}
}

// easeInOutCubic is t in [0, 1] eased at both ends.
func easeInOutCubic(t float32) float32 {
	if t < 0.5 {
		return 4 * float32(float32(t*t)*t)
	}
	u := float32(-2*t) + 2
	return 1 - float32(float32(u*u)*u)/2
}

// stutterFlash is whether a starved tube catches on b.
func stutterFlash(b clock.Beat) bool {
	if b.IsRest() {
		return false
	}
	t := b.MS() % stutterMS
	for _, w := range stutterFlashesMS {
		if t >= w[0] && t < w[1] {
			return true
		}
	}
	return false
}

func absDiff(a, b uint64) uint64 { return max(a, b) - min(a, b) }
