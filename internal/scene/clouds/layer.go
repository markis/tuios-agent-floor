package clouds

import (
	"math"
	"slices"
	"time"

	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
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
	// Whole is for a still image, which has no frame after it to fill in or grow
	// on: every drawn slice is drawn whole and grown, whatever the budgets.
	Whole bool
	// View is the theme's view through the windows, whose clouds these are: the
	// frame's theme's, for reading only.
	View *world.View
}

// A frame's budgets of masses to draw, newest first (decision 10): shapeDraws
// for rasters missing beyond the newest slice's, which are all drawn, and
// lightDraws for rasters a light step left behind (clouds.rs:800 DRAWS_AHEAD).
const (
	shapeDraws = 12
	lightDraws = 2
)

// Cache keeps each drawn slice's masses and rasters across frames: a slice's
// clouds keep their shape as they drift, so a frame draws only the masses of a
// slice that is new, one that grew or whose wall changed, and one a light step
// left behind, a few a frame. Its zero value is ready; it is not safe for
// concurrent use.
type Cache struct {
	// entries are by slice start, in Unix nanoseconds.
	entries map[int64]*entry
}

// shapeKey is everything a slice's masses are shaped by: clearRows is the
// glass rows over the view's city (geometry).
type shapeKey struct {
	start                  int64
	busy, grown, clearRows float32
	axisLen, glassH        int
}

// entry is one slice's masses, what they were shaped by, and by index each one's
// raster, nil until drawn, and the light it was drawn under.
type entry struct {
	shape   shapeKey
	masses  []mass
	rasters []*raster
	lights  []lightKey
}

// Layer is a frame's clouds, laid along the axis: an outside.Layer.
type Layer struct {
	// axisStart is the axis's west end, the first column the clouds lay: west
	// of it the sign hangs before the glass (outside.Wall.Axis).
	axisStart int
	// view is the theme's view, whose city glows on a night's shade and whose
	// clouds lean to the sky behind them by their depth.
	view *world.Sky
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

// Layer is the clouds of in's history on in's wall, in in's view, nil when no
// mass is drawn. It keeps in c the slices it draws and drops the rest.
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
	now := axisOf(in.CPU, in.Moment.Timing)
	drawn := drawnOf(in.CPU, in.Moment.Timing, now)
	key := keyOf(in.Moment.Sky)
	light := key.lighting(in.View.TheSky())
	c.refresh(drawn, &framing{at: in.Moment.Timing, whole: in.Whole, view: in.View, axis: axis, glassH: glassH, key: key, light: &light})
	return c.layerOf(in.View.TheSky(), drawn, axis, now, key, &light)
}

// framing is what a frame draws its slices at, on and under, and whether it is a
// still image's (Input.Whole); view is the theme's, whose city the clouds keep
// above.
type framing struct {
	at     clock.Timing
	whole  bool
	view   *world.View
	axis   layout.Span
	glassH int
	key    lightKey
	light  *lighting
}

// refresh brings c up to drawn's frame: each slice of drawn gets its masses as
// it is shaped now. The newest slice gets its every missing raster, and the
// others shapeDraws missing rasters among them, newest first. Then lightDraws
// rasters drawn under another light are drawn again, newest first, the newest
// slice's among them: that budget spares no slice. A still image's frame draws
// them all. It drops every entry drawn does not name.
func (c *Cache) refresh(drawn []busy.Slice, f *framing) {
	c.reshape(drawn, f)
	shapes, lights := shapeDraws, lightDraws
	if f.whole {
		shapes, lights = math.MaxInt, math.MaxInt
	}
	budget := shapes
	for i, s := range slices.Backward(drawn) {
		e := c.entries[s.Start.UnixNano()]
		switch {
		case e == nil:
		case i == len(drawn)-1:
			e.drawMissing(f, len(e.masses))
		default:
			budget -= e.drawMissing(f, budget)
		}
	}
	budget = lights
	for _, s := range slices.Backward(drawn) {
		if e := c.entries[s.Start.UnixNano()]; e != nil {
			budget -= e.relight(f, budget)
		}
	}
}

// reshape gives each slice of drawn that c lacks, or holds with another shape, an
// entry of its masses as shaped at f, grown whole in a still image's frame, none
// drawn; and drops every entry drawn does not name: a slice whose shape changed
// is laid only once drawn again.
func (c *Cache) reshape(drawn []busy.Slice, f *framing) {
	if c.entries == nil {
		c.entries = map[int64]*entry{}
	}
	g := geometryOf(f.view, f.axis, f.glassH)
	seen := make(map[int64]bool, len(drawn))
	for _, s := range drawn {
		id := s.Start.UnixNano()
		grown := float32(1)
		if !f.whole {
			grown = grownOf(s, f.at)
		}
		shape := shapeKey{start: id, busy: s.Busy, grown: grown, clearRows: g.clearRows, axisLen: f.axis.Len(), glassH: f.glassH}
		if e := c.entries[id]; e == nil || e.shape != shape {
			masses := massesOf(s, g, grown)
			if len(masses) == 0 {
				delete(c.entries, id)
				continue
			}
			c.entries[id] = &entry{
				shape: shape, masses: masses,
				rasters: make([]*raster, len(masses)), lights: make([]lightKey, len(masses)),
			}
		}
		seen[id] = true
	}
	for id := range c.entries {
		if !seen[id] {
			delete(c.entries, id)
		}
	}
}

// drawMissing draws, in order, up to n of e's rasters not drawn yet, under f's
// light, and is how many it drew.
func (e *entry) drawMissing(f *framing, n int) int {
	return e.drawWhere(f, n, func(k int) bool { return e.rasters[k] == nil })
}

// relight redraws, in order, up to n of e's rasters drawn under a light other
// than f's, and is how many it drew.
func (e *entry) relight(f *framing, n int) int {
	return e.drawWhere(f, n, func(k int) bool { return e.rasters[k] != nil && e.lights[k] != f.key })
}

// drawWhere draws, in order, up to n of e's rasters that want names, under f's
// light, and is how many it drew.
func (e *entry) drawWhere(f *framing, n int, want func(k int) bool) int {
	drew := 0
	for k := range e.masses {
		if drew == n {
			break
		}
		if want(k) {
			e.rasters[k], e.lights[k] = f.light.draw(&e.masses[k], f.glassH), f.key
			drew++
		}
	}
	return drew
}

// layerOf is drawn's masses whose rasters c holds, each at its slice's column
// along axis at now, under the light of key, in the view v.
func (c *Cache) layerOf(v *world.Sky, drawn []busy.Slice, axis layout.Span, now time.Time, key lightKey, light *lighting) *Layer {
	l := &Layer{axisStart: axis.Start, view: v, tones: light.tones, night: key.nightShare()}
	for _, d := range depths {
		for _, s := range drawn {
			e := c.entries[s.Start.UnixNano()]
			if e == nil {
				continue
			}
			col := columnOf(axis, s.Moment(), now)
			for k, r := range e.rasters {
				if r != nil && e.masses[k].depth == d {
					l.masses = append(l.masses, placed{start: s.Start, depth: d, col: col, raster: r})
				}
			}
		}
	}
	if len(l.masses) == 0 {
		return nil
	}
	return l
}

// glowSeed seeds the noise the city's glow takes a night's shade in patches by
// (clouds.rs:412).
const glowSeed uint64 = 0x617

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
		return memo.mix(l.tone(here.band, x), under, l.view.CloudSkyMix[l.masses[here.mass].depth])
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
// city's glow in patches along the axis. The view's CityGlow takes a shade
// CityGlowStep of the way past GlowNight of night, in patches GlowGrain cells
// across, over GlowShare of them (clouds.rs:412, 631-641).
func (l *Layer) tone(b band, x int) pix.RGB {
	t, v := l.tones[b], l.view
	if b == shade && l.night > v.GlowNight && noise(glowSeed, (float32(x)+0.5-float32(l.axisStart))/v.GlowGrain) > v.GlowShare {
		t = t.Mix(v.CityGlow, v.CityGlowStep)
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
	share               float32
	ok                  bool
}

// mix is tone leaning share to behind, its row's sky: share is how far a cloud
// at its depth leans to the sky behind it (the view's CloudSkyMix, clouds.rs:55).
func (m *mixMemo) mix(tone, behind pix.RGB, share float32) pix.RGB {
	if !m.ok || m.tone != tone || m.behind != behind || m.share != share {
		*m = mixMemo{tone: tone, behind: behind, share: share, mixed: tone.Mix(behind, share), ok: true}
	}
	return m.mixed
}
