package outside

import (
	"math"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
)

// discPart is what a point of the disc's reach is.
type discPart int

const (
	partNone discPart = iota
	partLit
	partDark
	partHalo
)

// disc is the sun or the moon on its arc (celestial.rs Disc).
type disc struct {
	cx, cy, r, vis, litFrac float32
	litRight                bool
	body                    sky.BodyKind
	// glow is how far the halo reaches past the limb, and glowAlpha its
	// strongest blend toward the core.
	glow, glowAlpha float32
}

// discOf is the body's disc on w, as the view draws it: false when it is down
// or too faint (celestial.rs:72). The view gives the disc's radius, where the
// horizon sits down the wall band and how much of the band the arc climbs, the
// altitude over which it fades in, the visibility below which it is not drawn,
// and its halo.
func discOf(s *sky.Sky, v *world.Sky, w Wall) (disc, bool) {
	e := s.Body()
	if e.Altitude <= 0 {
		return disc{}, false
	}
	nightGate := float32(1)
	if e.Kind == sky.Moon {
		nightGate = s.Nightfall()
	}
	vis := float32(float32(s.Transmission().Disc*nightGate) * min(e.Altitude/v.HorizonFade, 1))
	if vis < v.MinDiscVis {
		return disc{}, false
	}
	run := w.Run()
	sweepLeft := float32(run.Start) + v.DiscRadius
	sweepRight := max(float32(run.End)-v.DiscRadius, sweepLeft)
	cx := sweepLeft + e.Azimuth*(sweepRight-sweepLeft)
	band := float32(w.BandH)
	horizonY := band * v.HorizonFrac
	cy := horizonY - e.Altitude*(band*v.ArcRiseFrac)
	litFrac, litRight := float32(1), true
	if e.Kind == sky.Moon {
		litFrac, litRight = s.MoonPhase(), s.MoonWaxing()
	}
	return disc{
		cx: cx, cy: cy, r: v.DiscRadius, vis: vis, litFrac: litFrac, litRight: litRight, body: e.Kind,
		glow: v.GlowRadius, glowAlpha: v.GlowAlpha,
	}, true
}

// hostedBy is whether the disc's center is over bay (celestial.rs:115).
func (d *disc) hostedBy(bay layout.WindowBay) bool {
	return d.cx >= float32(bay.X) && d.cx < float32(bay.X+bay.W)
}

// at is the part of the disc at (x, y), and for the halo how strong, 1 at the
// limb to 0 at its reach (celestial.rs:119).
func (d *disc) at(x, y float32) (discPart, float32) { //nolint:gocritic // nonamedreturns forbids naming them
	dx, dy := x-d.cx, y-d.cy
	dist := float32(math.Sqrt(float64(dx*dx + dy*dy)))
	switch {
	case dist <= d.r:
		if d.litFrac >= 1 {
			return partLit, 0
		}
		chord := max(d.r*d.r-dy*dy, 0)
		terminator := (1 - 2*d.litFrac) * float32(math.Sqrt(float64(chord)))
		toward := dx
		if !d.litRight {
			toward = -dx
		}
		if toward >= terminator {
			return partLit, 0
		}
		return partDark, 0
	case dist <= d.r+d.glow:
		return partHalo, 1 - (dist-d.r)/d.glow
	}
	return partNone, 0
}

// haloPeak is the halo's strongest blend (celestial.rs:143).
func (d *disc) haloPeak() float32 { return d.vis * d.glowAlpha * d.litFrac }
