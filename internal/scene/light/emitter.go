// Package light works out every light in the office, pixel-free: where each
// emitter stands, what shape it lights and how strongly this frame, and the
// contact shadows on the floor. A painter picks the colors from its theme, save a
// monitor's, which the work on it has; it never decides where a light falls or how
// bright it is.
package light

import (
	"math"

	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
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

// Spill lies below a W-wide window at X, from row Top down Depth rows: fading
// linearly, widening by a column every two rows up to Widen on either side, and
// leaning Slant columns per row.
type Spill struct {
	X, W, Top    int
	Slant        float32
	Depth, Widen int
}

// Patch is the W by H cells whose lower row holds Center in its middle, falling
// off by Manhattan distance from it to nothing at its far corners; the center
// gets Share of the strength.
type Patch struct {
	Center layout.Point
	W, H   int
	Share  float32
}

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
	for dy := range s.Depth {
		r := s.row(dy)
		minX, maxX = min(minX, r.Start), max(maxX, r.End)
	}
	minX = max(minX, 0)
	return layout.Bounds{X: minX, Y: s.Top, W: max(maxX, 0) - minX, H: s.Depth}
}

func (s Spill) peak(strength float32) float32 { return strength }

func (s Spill) level(strength float32, x, y int) float32 {
	dy := y - s.Top
	if dy < 0 || dy >= s.Depth {
		return 0
	}
	if !s.row(dy).Contains(x) {
		return 0
	}
	return strength * (1 - float32(dy)/float32(s.Depth))
}

// row is the columns its row dy spans, unclipped: the window's own columns
// leaning Slant per row and widening by one every two rows up to Widen.
func (s Spill) row(dy int) layout.Span {
	widen := min(dy/2, s.Widen)
	base := s.X + int(math.Round(float64(s.Slant*float32(dy))))
	return layout.Span{Start: base - widen, End: base + s.W + widen}
}

func (p Patch) bounds() layout.Bounds {
	y0 := max(p.Center.Y-(p.H-1), 0)
	return layout.Bounds{X: max(p.Center.X-p.W/2, 0), Y: y0, W: p.W, H: p.Center.Y + 1 - y0}
}

func (p Patch) peak(strength float32) float32 { return strength * p.Share }

func (p Patch) level(strength float32, x, y int) float32 {
	b := p.bounds()
	if !b.Contains(layout.Point{X: x, Y: y}) {
		return 0
	}
	// From the middle of the box, which at the canvas's west edge is not the center's
	// own column.
	dx, dy := x-b.X-p.W/2, p.Center.Y-y
	dist := float32(max(dx, -dx)+dy) / p.reach()
	return min(max(float32(strength*max(1-dist, 0))*p.Share, 0), 1)
}

// reach is the Manhattan distance from its center to its far corners, where it
// has faded out: at least one, so that a patch of one cell is all center.
func (p Patch) reach() float32 { return float32(max(p.W/2+p.H-1, 1)) }

func sqrt32(x float32) float32 { return float32(math.Sqrt(float64(x))) }
