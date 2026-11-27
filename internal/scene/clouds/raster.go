package clouds

import (
	"math"

	"tuios-office/internal/scene/layout"
)

// raster is one mass's bands, in its slice's own frame: what a layer lays at the
// slice's column, and what a Cache keeps (clouds.rs:705 MassRaster).
type raster struct {
	// x0 and y0 are its first column, about the slice's x, and its first row,
	// from the glass's top.
	x0, y0 int
	w, h   int
	// bands are its cells row by row, none where the mass is not.
	bands []band
}

// draw is m's bands over glass glassH tall, closed: a notch narrower than
// closeReach fills (clouds.rs:1046 at 1x).
func (l *lighting) draw(m *mass, glassH int) *raster {
	k := max(int(math.Round(float64(closeReach))), 1)
	e := m.extent()
	x0 := int(floor32(e.west-slit)) - k
	x1 := int(ceil32(e.east+slit)) + k
	y0 := int(floor32(min(m.top(), 0))) - k
	w, h := max(x1-x0, 0), max(glassH-y0, 0)
	unit := func(i int) (float32, float32) {
		return float32(x0+i%w) + 0.5, float32(y0+i/w) + 0.5
	}
	raw := make([]bool, w*h)
	for i := range raw {
		raw[i] = m.inside(unit(i))
	}
	solid := erode(dilate(raw, w, h, k), w, h, k)
	bands := make([]band, w*h)
	for i := range bands {
		bands[i] = none
		if solid[i] {
			x, y := unit(i)
			bands[i] = l.band(m, x, y)
		}
	}
	return &raster{x0: x0, y0: y0, w: w, h: h, bands: bands}
}

// drawAll is each of masses's rasters, by index.
func (l *lighting) drawAll(masses []mass, glassH int) []*raster {
	out := make([]*raster, len(masses))
	for i := range masses {
		out[i] = l.draw(&masses[i], glassH)
	}
	return out
}

// cover is what one cell of a window's glass shows of the clouds: a band of one
// of the layer's masses, or none.
type cover struct {
	band band
	// mass is the mass's place in its layer.
	mass int
}

// lay lays r's bands, as mass m's, over px, a grid cols wide whose first column
// is r's own column west, covering what is there (clouds.rs:722).
func (r *raster) lay(m, west int, px []cover, cols int) {
	rows := len(px) / max(cols, 1)
	xs, ys := clip(r.x0-west, r.w, cols), clip(r.y0, r.h, rows)
	if xs.Empty() {
		return
	}
	col0 := r.x0 - west + xs.Start
	for y := ys.Start; y < ys.End; y++ {
		row := (r.y0 + y) * cols
		src := r.bands[y*r.w+xs.Start : y*r.w+xs.End]
		dst := px[row+col0 : row+col0+len(src)]
		for i, b := range src {
			if b != none {
				dst[i] = cover{band: b, mass: m}
			}
		}
	}
}

// clip is the cells 0..n of a run that land in 0..end when shifted by from.
func clip(from, n, end int) layout.Span {
	lo, hi := max(0, min(-from, n)), max(0, min(end-from, n))
	return layout.Span{Start: lo, End: max(hi, lo)}
}

// dilate is m, cols×rows, grown by a square k cells out (clouds.rs:1604).
func dilate(m []bool, cols, rows, k int) []bool { return morph(m, cols, rows, k, true) }

// erode is m, cols×rows, shrunk by a square k cells in (clouds.rs:1609).
func erode(m []bool, cols, rows, k int) []bool { return morph(m, cols, rows, k, false) }

// morph is a horizontal pass then a vertical one, each cell any (grow) or all
// of the run k either side of it, clipped to the grid (clouds.rs:1613).
func morph(m []bool, cols, rows, k int, grow bool) []bool {
	pass := func(src []bool, horizontal bool) []bool {
		out := make([]bool, rows*cols)
		for i := range out {
			x, y := i%cols, i/cols
			along, n, step, first := x, cols, 1, y*cols
			if !horizontal {
				along, n, step, first = y, rows, cols, x
			}
			hit := !grow
			for j := max(along-k, 0); j <= min(along+k, n-1); j++ {
				if src[first+j*step] == grow {
					hit = grow
					break
				}
			}
			out[i] = hit
		}
		return out
	}
	return pass(pass(m, true), false)
}

// despeckle gives a lone cell, one whose band none of its mass's 4-neighbors
// share while at least three of them are its mass's, the band most of them
// have, a tie to the later band: at 1x a lone cell is noise, not form
// (clouds.rs:1641).
func despeckle(px []cover, cols, rows int) {
	snapshot := make([]cover, len(px))
	copy(snapshot, px)
	for i, c := range snapshot {
		if c.band == none {
			continue
		}
		x, y := i%cols, i/cols
		var nb [3]int
		for _, n := range [4][2]int{{x - 1, y}, {x + 1, y}, {x, y - 1}, {x, y + 1}} {
			if n[0] < 0 || n[0] >= cols || n[1] < 0 || n[1] >= rows {
				continue
			}
			if o := snapshot[n[1]*cols+n[0]]; o.band != none && o.mass == c.mass {
				nb[o.band]++
			}
		}
		if nb[lit]+nb[body]+nb[shade] >= 3 && nb[c.band] == 0 {
			most := lit
			for _, b := range [...]band{lit, body, shade} {
				if nb[b] >= nb[most] {
					most = b
				}
			}
			px[i] = cover{band: most, mass: c.mass}
		}
	}
}
