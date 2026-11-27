package outside

import (
	"math"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
)

const (
	// discRadius is the sun's and the moon's radius in cells (celestial.rs:46).
	discRadius float32 = 5
	// glowRadius is how far the halo reaches past the limb (celestial.rs:47).
	glowRadius float32 = 3
	// glowAlpha is the halo's strongest blend toward the core (celestial.rs:48).
	glowAlpha float32 = 0.55
	// horizonFrac is where the horizon sits down the wall band (celestial.rs:59).
	horizonFrac float32 = 0.55
	// arcRiseFrac is how much of the band the arc climbs (celestial.rs:60).
	arcRiseFrac float32 = 0.80
	// minDiscVis is the visibility below which no disc is drawn (celestial.rs:63).
	minDiscVis float32 = 0.08
	// horizonFade is the altitude over which a disc fades in (celestial.rs:66).
	horizonFade float32 = 0.1
)

// moonShadow is the moon's unlit side (celestial.rs:52).
var moonShadow = pix.RGB{R: 30, G: 34, B: 52}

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
}

// discOf is the body's disc on w, false when it is down or too faint
// (celestial.rs:72).
func discOf(s *sky.Sky, w Wall) (disc, bool) {
	e := s.Body()
	if e.Altitude <= 0 {
		return disc{}, false
	}
	nightGate := float32(1)
	if e.Kind == sky.Moon {
		nightGate = s.Nightfall()
	}
	vis := float32(float32(s.Transmission().Disc*nightGate) * min(e.Altitude/horizonFade, 1))
	if vis < minDiscVis {
		return disc{}, false
	}
	run := w.Run()
	sweepLeft := float32(run.Start) + discRadius
	sweepRight := max(float32(run.End)-discRadius, sweepLeft)
	cx := sweepLeft + e.Azimuth*(sweepRight-sweepLeft)
	band := float32(w.BandH)
	horizonY := band * horizonFrac
	cy := horizonY - e.Altitude*(band*arcRiseFrac)
	litFrac, litRight := float32(1), true
	if e.Kind == sky.Moon {
		litFrac, litRight = s.MoonPhase(), s.MoonWaxing()
	}
	return disc{cx: cx, cy: cy, r: discRadius, vis: vis, litFrac: litFrac, litRight: litRight, body: e.Kind}, true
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
	case dist <= d.r+glowRadius:
		return partHalo, 1 - (dist-d.r)/glowRadius
	}
	return partNone, 0
}

// haloPeak is the halo's strongest blend (celestial.rs:143).
func (d *disc) haloPeak() float32 { return d.vis * glowAlpha * d.litFrac }
