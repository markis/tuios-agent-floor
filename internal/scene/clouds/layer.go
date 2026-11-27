package clouds

import (
	"slices"
	"time"

	"tuios-office/internal/busy"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/outside"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
)

// Input is what a frame's clouds are drawn from.
type Input struct {
	// Moment is the frame's sky and instant: the light the clouds are cut under,
	// and the now their axis ends at.
	Moment *sky.Moment
	// Wall is the north wall, whose glass spans the axis.
	Wall outside.Wall
	// CPU is the history's closed slices; nil for no clouds.
	CPU []busy.Slice
}

// redrawBudget is how many slices a frame redraws for a light step, newest
// first (decision 7).
const redrawBudget = 4

// Cache keeps each drawn slice's masses and rasters across frames: a slice's
// clouds keep their shape as they drift, so a frame draws only a slice that is
// new, one whose wall changed, and a few a light step left behind. Its zero
// value is ready; it is not safe for concurrent use.
type Cache struct {
	// entries are by slice start, in Unix nanoseconds.
	entries map[int64]*entry
}

// shapeKey is everything a slice's masses are shaped by.
type shapeKey struct {
	start           int64
	busy            float32
	axisLen, glassH int
}

// entry is one slice's masses, their rasters by index, and what they were drawn
// from.
type entry struct {
	shape   shapeKey
	light   lightKey
	masses  []mass
	rasters []*raster
}

// Layer is a frame's clouds, laid along the axis: an outside.Layer.
type Layer struct {
	// axisStart is the axis's west end, the first column the clouds lay: west
	// of it the sign hangs before the glass (outside.Wall.Axis).
	axisStart int
	// tones are the frame's light's, by band, and night its share of night.
	tones [3]pix.RGB
	night float32
	// masses are far first, then mid, then near, and within a depth the older
	// slice first: the later covers.
	masses []placed
}

// placed is one mass as its layer lays it.
type placed struct {
	// start is its slice's.
	start time.Time
	depth depth
	// col is the column its slice's moment stands at (columnOf); its raster's
	// columns count from it.
	col    int
	raster *raster
}

var _ outside.Layer = (*Layer)(nil)

// Layer is the clouds of in's history on in's wall, nil when no mass is drawn.
// It keeps in c the slices it draws and drops the rest.
func (c *Cache) Layer(in *Input) *Layer {
	if in == nil || in.Moment == nil {
		c.entries = nil
		return nil
	}
	axis, glassH := in.Wall.Axis(), in.Wall.GlassH()
	if axis.Empty() || glassH <= 0 {
		c.entries = nil
		return nil
	}
	drawn := drawnOf(in.CPU, in.Moment.Timing)
	key := keyOf(in.Moment.Sky)
	light := key.lighting()
	c.refresh(drawn, &framing{axis: axis, glassH: glassH, key: key, light: &light})
	return c.layerOf(drawn, axis, axisNow(in.Moment.Timing), key, &light)
}

// framing is what a frame draws its slices on and under.
type framing struct {
	axis   layout.Span
	glassH int
	key    lightKey
	light  *lighting
}

// refresh draws, newest first, each of drawn that c lacks or holds for another
// wall, and redraws up to redrawBudget that c holds under another light; it then
// drops every entry drawn does not name.
func (c *Cache) refresh(drawn []busy.Slice, f *framing) {
	if c.entries == nil {
		c.entries = map[int64]*entry{}
	}
	g := geometryOf(f.axis, f.glassH)
	seen := make(map[int64]bool, len(drawn))
	budget := redrawBudget
	for _, s := range slices.Backward(drawn) {
		id := s.Start.UnixNano()
		shape := shapeKey{start: id, busy: s.Busy, axisLen: f.axis.Len(), glassH: f.glassH}
		e := c.entries[id]
		switch {
		case e == nil || e.shape != shape:
			masses := massesOf(s, g)
			if len(masses) == 0 {
				delete(c.entries, id)
				continue
			}
			c.entries[id] = &entry{shape: shape, light: f.key, masses: masses, rasters: f.light.drawAll(masses, f.glassH)}
		case e.light != f.key && budget > 0:
			e.rasters, e.light = f.light.drawAll(e.masses, f.glassH), f.key
			budget--
		}
		seen[id] = true
	}
	for id := range c.entries {
		if !seen[id] {
			delete(c.entries, id)
		}
	}
}

// layerOf is drawn's masses as c holds them, each at its slice's column along
// axis at now, under the light of key.
func (c *Cache) layerOf(drawn []busy.Slice, axis layout.Span, now time.Time, key lightKey, light *lighting) *Layer {
	l := &Layer{axisStart: axis.Start, tones: light.tones, night: key.nightShare()}
	for _, d := range depths {
		for _, s := range drawn {
			e := c.entries[s.Start.UnixNano()]
			if e == nil {
				continue
			}
			col := columnOf(axis, s.Moment(), now)
			for k := range e.masses {
				if e.masses[k].depth == d {
					l.masses = append(l.masses, placed{start: s.Start, depth: d, col: col, raster: e.rasters[k]})
				}
			}
		}
	}
	if len(l.masses) == 0 {
		return nil
	}
	return l
}

// The city's warm light on a night's shade (clouds.rs:412, 631-641).
var cityGlow = pix.RGB{R: 104, G: 74, B: 62}

const (
	cityGlowStep float32 = 0.16
	// The glow takes a shade past glowNight of night, in patches glowGrain
	// cells across, over glowShare of them.
	glowNight float32 = 0.5
	glowGrain float32 = 9.0
	glowShare float32 = 0.5
	glowSeed  uint64  = 0x617
)

// Paint lays the clouds on v's glass, behind every cell front says the city
// stands in (clouds.rs:1191 at 1x, no rain and no bolt). A nil layer paints
// nothing.
func (l *Layer) Paint(v *outside.View, front func(x, gy int) bool) {
	if l == nil || v == nil {
		return
	}
	glass := v.Glass()
	if glass.W <= 0 || glass.H <= 0 || glass.Right() <= l.axisStart {
		return
	}
	if front == nil {
		front = func(_, _ int) bool { return false }
	}
	px := l.grid(glass)
	despeckle(px, glass.W, glass.H)
	skies := rowSkies(v, px, glass, front)
	var memo mixMemo
	v.Each(func(x, _, gy int, c pix.RGB) pix.RGB {
		here := px[gy*glass.W+x-glass.X]
		if here.band == none || front(x, gy) {
			return c
		}
		under := c
		if s := skies[gy]; s.n > 0 {
			under = s.average()
		}
		return memo.mix(l.tone(here.band, x), under, l.masses[here.mass].depth)
	})
}

// grid is the nearest mass's band at each cell of glass, row by row, and which
// mass: the far laid first, so the nearer covers. No cell west of the axis has
// one: a mass at the axis's west end reaches past it, where the sign hangs, and
// the clouds keep to their axis.
func (l *Layer) grid(glass layout.Bounds) []cover {
	px := make([]cover, glass.W*glass.H)
	for i := range px {
		px[i] = cover{band: none}
	}
	from := max(glass.X, l.axisStart)
	for m := range l.masses {
		p := &l.masses[m]
		west := p.col + p.raster.x0
		if west >= glass.Right() || west+p.raster.w <= from {
			continue
		}
		p.raster.lay(m, glass.X-p.col, px, glass.W)
	}
	cut := min(from, glass.Right()) - glass.X
	for y := range glass.H {
		for i := range cut {
			px[y*glass.W+i] = cover{band: none}
		}
	}
	return px
}

// tone is the frame's tone of b at column x: a night's shade warmed by the
// city's glow in patches along the axis.
func (l *Layer) tone(b band, x int) pix.RGB {
	t := l.tones[b]
	if b == shade && l.night > glowNight && noise(glowSeed, (float32(x)+0.5-float32(l.axisStart))/glowGrain) > glowShare {
		t = t.Mix(cityGlow, cityGlowStep)
	}
	return t
}

// rowSky is what the glass cells of one row show, summed.
type rowSky struct {
	n   uint32
	sum [3]uint32
}

// average is the sum's average, each channel's integer division (clouds.rs:1238).
func (s rowSky) average() pix.RGB {
	return pix.RGB{R: uint8(s.sum[0] / s.n), G: uint8(s.sum[1] / s.n), B: uint8(s.sum[2] / s.n)} //nolint:gosec // an average of uint8s
}

// rowSkies is what each glass row of v a mass covers shows behind the clouds,
// summed: the cells front fills left out, and every row no mass covers empty.
func rowSkies(v *outside.View, px []cover, glass layout.Bounds, front func(x, gy int) bool) []rowSky {
	clouded := make([]bool, glass.H)
	for i, c := range px {
		if c.band != none {
			clouded[i/glass.W] = true
		}
	}
	skies := make([]rowSky, glass.H)
	v.Each(func(x, _, gy int, c pix.RGB) pix.RGB {
		if !clouded[gy] || front(x, gy) {
			return c
		}
		s := &skies[gy]
		s.n++
		s.sum[0] += uint32(c.R)
		s.sum[1] += uint32(c.G)
		s.sum[2] += uint32(c.B)
		return c
	})
	return skies
}

// mixMemo is the last tone mixed into a row's sky: a run of cells mixes one tone
// into one sky, mixed once.
type mixMemo struct {
	tone, behind, mixed pix.RGB
	depth               depth
	ok                  bool
}

// mix is tone leaning d's share to behind, its row's sky.
func (m *mixMemo) mix(tone, behind pix.RGB, d depth) pix.RGB {
	if !m.ok || m.tone != tone || m.behind != behind || m.depth != d {
		*m = mixMemo{tone: tone, behind: behind, depth: d, mixed: tone.Mix(behind, d.skyMix()), ok: true}
	}
	return m.mixed
}
