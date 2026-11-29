package room

import (
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/world"
)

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

// tick is the sign's light in the frame of now, on beat, of an office in mood,
// the sign of the theme p is. A room that is dimmed starves its sign whatever the
// mood, and nothing else does: a gap between transcripts, or the last agent still
// walking out of a lit room, can't drop it. A count that changes inside a mood
// changes nothing, and a mood that turns mid-fade fades from the light it meets.
func (n *neon) tick(p parts, mood tally.Mood, dimmed bool, beat clock.Beat, now time.Time) light.NeonLevels {
	sign := p.sign
	to := p.levelsOf(mood, dimmed)
	fade := time.Duration(sign.FadeMS) * time.Millisecond
	since := max(now.Sub(n.last), 0)
	if !n.drawn || since.Milliseconds() > int64(sign.FadeMS) {
		n.to, n.faded = to, fade
	} else {
		n.faded = min(n.faded+since, fade)
	}
	current := n.current(sign.FadeMS)
	if n.to != to {
		n.from, n.to, n.faded = current, to, 0
	}
	// In loop time, which Calm paces slower than the wall clock, so that Calm plays
	// the stutter slower rather than never. A painter that steps further than a flash
	// would skip some and hold others: it gets the starved tube, steady.
	drawable := n.drawn && absDiff(beat.MS(), n.lastMS) <= shortestFlashMS(sign)
	n.drawn, n.last, n.lastMS = true, now, beat.MS()
	// Only a tube that has landed on starved stutters, not one coasting down, and
	// only in a theme whose sign dims: one that does not is never starved.
	if p.signals.NeonDim && dimmed && current == p.levelsOf(mood, true) && drawable && stutterFlash(sign, beat) {
		return p.shown(sign.Flash)
	}
	return current
}

// levelsOf is the light of a sign of mood in a room that is dimmed or not, as
// p's theme shows it.
func (p parts) levelsOf(mood tally.Mood, dimmed bool) light.NeonLevels {
	n := p.sign
	if dimmed {
		return p.shown(n.Vacant)
	}
	switch mood.Kind {
	case tally.MoodAlert:
		return p.shown(n.Alert)
	case tally.MoodRunning:
		return p.shown(n.Running)
	case tally.MoodCalm, tally.MoodEmpty:
	}
	return p.shown(n.Calm)
}

// shown is l as the signals of p's theme let its sign show it: never turned to
// its alert hue without NeonAlert, and never dimmed without NeonDim.
func (p parts) shown(l world.NeonLevels) light.NeonLevels {
	out := light.NeonLevels(l)
	if !p.signals.NeonAlert {
		out.Alert = 0
	}
	if !p.signals.NeonDim {
		out.Power = 1
	}
	return out
}

// current is the sign's light as far as it has faded through a fade fadeMS long:
// its target exactly, once it has landed.
func (n *neon) current(fadeMS int) light.NeonLevels {
	t := easeInOutCubic(float32(n.faded.Milliseconds()) / float32(fadeMS))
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

// stutterFlash is whether sign's starved tube catches on b: in one of its flash
// windows, [start, end) ms into its stutter.
func stutterFlash(sign *world.Neon, b clock.Beat) bool {
	if b.IsRest() {
		return false
	}
	t := b.MS() % wholeMS(sign.StutterMS)
	for _, w := range sign.StutterFlashesMS {
		if t >= wholeMS(w[0]) && t < wholeMS(w[1]) {
			return true
		}
	}
	return false
}

// shortestFlashMS is the shortest of sign's flashes, which is the longest step of
// loop time a flash can still be drawn across; its whole stutter with none.
func shortestFlashMS(sign *world.Neon) uint64 {
	shortest := wholeMS(sign.StutterMS)
	for _, w := range sign.StutterFlashesMS {
		shortest = min(shortest, wholeMS(w[1]-w[0]))
	}
	return shortest
}

// wholeMS is a theme's whole milliseconds, which it never sets below 0 (world.Load),
// as a beat counts them.
func wholeMS(v int) uint64 { return uint64(max(v, 0)) }

func absDiff(a, b uint64) uint64 { return max(a, b) - min(a, b) }
