// Package light works out every light in the office, pixel-free: where each
// emitter stands, what shape it lights and how strongly this frame, and the
// contact shadows on the floor. A painter picks the colors from its theme, save a
// monitor's, which the work on it has; it never decides where a light falls or how
// bright it is.
package light

import (
	"math"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
)

const (
	// FloorLampRadius is the floor lamp's halo: a room-corner fixture, so much
	// wider than a desk lamp's pool.
	FloorLampRadius = 11
	// DeskLampRadius keeps a desk lamp's diameter under the desk's width: a
	// larger pool washes the neighboring workstations.
	DeskLampRadius = 5
	// NeonHaloRadius is how far the neon halo reaches past its panel.
	NeonHaloRadius = 7
	// SpillDepth is how far below its window the sun's spill reaches, in rows.
	SpillDepth = 12

	// spillMaxWiden is the most the spill widens past the window on either side.
	spillMaxWiden = 3

	// monitorHaloW and monitorHaloH are a monitor halo's footprint.
	monitorHaloW, monitorHaloH = 5, 2
	// monitorHaloShare is the share of its level the halo's center gets.
	monitorHaloShare float32 = 0.4
	// monitorHaloReach is the Manhattan distance from the halo's center to its far
	// corners, where it has faded out.
	monitorHaloReach float32 = monitorHaloW/2 + monitorHaloH - 1
)

// EmitterKind is what an emitter is, for the painter choosing its color.
type EmitterKind int

const (
	FloorLamp EmitterKind = iota
	DeskLamp
	// MonitorHalo hangs over a monitor lit by work, whose Hue it has.
	MonitorHalo
	NeonGlow
	WindowSpill
)

// Light is the shape an emitter lights and how its light falls off across it,
// in layout units. Each shape gives its brightest cell a fixed share of the
// emitter's strength: all of it, unless the shape says otherwise.
type Light interface {
	bounds() layout.Bounds
	peak(strength float32) float32
	level(strength float32, x, y int) float32
}

// Halo is a disc falling off linearly from Center to Radius; its center gets
// Share of the strength.
type Halo struct {
	Center layout.Point
	Radius int
	Share  float32
}

// Glow lies around a W by H panel at At: the square of how much of Reach is left
// past its edge, and nothing inside the panel.
type Glow struct {
	At          layout.Point
	W, H, Reach int
}

// Spill lies below a W-wide window at X, from row Top down SpillDepth rows:
// fading linearly, widening by a column every two rows, and leaning Slant
// columns per row.
type Spill struct {
	X, W, Top int
	Slant     float32
}

// Patch is the 5 by 2 cells whose lower row holds Center in its middle, falling off
// by Manhattan distance from it; the center gets a fixed share of the strength.
type Patch struct{ Center layout.Point }

// Emitter is one light in the room this frame.
type Emitter struct {
	Kind  EmitterKind
	Light Light
	// Strength is how lit it is; its Light sets what share of this its
	// brightest cell gets.
	Strength float32
	// Hue is a MonitorHalo's color, and no other kind's.
	Hue pix.RGB
}

// Bounds is the box it can light: LevelAt is 0 everywhere else. The right and
// bottom edges are just past the last column and row.
func (e Emitter) Bounds() layout.Bounds { return e.Light.bounds() }

// Peak is the strength its brightest cell gets: the top of the ramp a painter
// steps LevelAt down.
func (e Emitter) Peak() float32 { return e.Light.peak(e.Strength) }

// LevelAt is the blend strength it lights cell (x, y) with, 0 where it doesn't
// reach.
func (e Emitter) LevelAt(x, y int) float32 { return e.Light.level(e.Strength, x, y) }

func (h Halo) bounds() layout.Bounds {
	x0, y0 := max(h.Center.X-h.Radius, 0), max(h.Center.Y-h.Radius, 0)
	return layout.Bounds{X: x0, Y: y0, W: h.Center.X + h.Radius - x0, H: h.Center.Y + h.Radius - y0}
}

func (h Halo) peak(strength float32) float32 { return strength * h.Share }

func (h Halo) level(strength float32, x, y int) float32 {
	peak := strength * h.Share
	r2max := float32(h.Radius) * float32(h.Radius)
	dx := float32(x) - float32(h.Center.X)
	dy := float32(y) - float32(h.Center.Y)
	r2 := float32(dx*dx) + float32(dy*dy)
	if r2 > r2max {
		return 0
	}
	return (1 - sqrt32(r2/r2max)) * peak
}

func (g Glow) bounds() layout.Bounds {
	x0, y0 := max(g.At.X-g.Reach, 0), max(g.At.Y-g.Reach, 0)
	return layout.Bounds{X: x0, Y: y0, W: g.At.X + g.W + g.Reach - x0, H: g.At.Y + g.H + g.Reach - y0}
}

// peak: nothing lights inside the panel, so its brightest cells stand one out
// from its edge.
func (g Glow) peak(strength float32) float32 {
	near := 1 - 1/float32(g.Reach)
	return float32(strength*near) * near
}

func (g Glow) level(strength float32, x, y int) float32 {
	left, right := float32(g.At.X), float32(g.At.X+g.W-1)
	top, bottom := float32(g.At.Y), float32(g.At.Y+g.H-1)
	fx, fy := float32(x), float32(y)
	dx := max(left-fx, fx-right, 0)
	dy := max(top-fy, fy-bottom, 0)
	leftOfReach := 1 - sqrt32(float32(dx*dx)+float32(dy*dy))/float32(g.Reach)
	if !(dx > 0 || dy > 0) || leftOfReach <= 0 {
		return 0
	}
	return float32(strength*leftOfReach) * leftOfReach
}

func (s Spill) bounds() layout.Bounds {
	minX, maxX := math.MaxInt, math.MinInt
	for dy := range SpillDepth {
		r := spillRow(s.X, s.W, s.Slant, dy)
		minX, maxX = min(minX, r.Start), max(maxX, r.End)
	}
	minX = max(minX, 0)
	return layout.Bounds{X: minX, Y: s.Top, W: max(maxX, 0) - minX, H: SpillDepth}
}

func (s Spill) peak(strength float32) float32 { return strength }

func (s Spill) level(strength float32, x, y int) float32 {
	dy := y - s.Top
	if dy < 0 || dy >= SpillDepth {
		return 0
	}
	if !spillRow(s.X, s.W, s.Slant, dy).Contains(x) {
		return 0
	}
	return strength * (1 - float32(dy)/SpillDepth)
}

// spillRow is the columns row dy of a spill spans, unclipped: the window's own
// columns leaning slant per row and widening by one every two rows up to
// spillMaxWiden.
func spillRow(x, w int, slant float32, dy int) layout.Span {
	widen := min(dy/2, spillMaxWiden)
	base := x + int(math.Round(float64(slant*float32(dy))))
	return layout.Span{Start: base - widen, End: base + w + widen}
}

func (p Patch) bounds() layout.Bounds {
	y0 := max(p.Center.Y-(monitorHaloH-1), 0)
	return layout.Bounds{X: max(p.Center.X-monitorHaloW/2, 0), Y: y0, W: monitorHaloW, H: p.Center.Y + 1 - y0}
}

func (p Patch) peak(strength float32) float32 { return strength * monitorHaloShare }

func (p Patch) level(strength float32, x, y int) float32 {
	b := p.bounds()
	if !b.Contains(layout.Point{X: x, Y: y}) {
		return 0
	}
	// From the middle of the box, which at the canvas's west edge is not the center's
	// own column.
	dx, dy := x-b.X-monitorHaloW/2, p.Center.Y-y
	dist := float32(max(dx, -dx)+dy) / monitorHaloReach
	return min(max(float32(strength*max(1-dist, 0))*monitorHaloShare, 0), 1)
}

func sqrt32(x float32) float32 { return float32(math.Sqrt(float64(x))) }
