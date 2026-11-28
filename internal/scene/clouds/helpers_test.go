package clouds

import (
	"testing"
	"time"

	"tuios-office/internal/busy"
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/outside"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world/worldtest"
)

// wallAt is the north wall of a w×h scene on the ground floor.
func wallAt(tb testing.TB, w, h int) outside.Wall {
	tb.Helper()
	s, ok := layout.Compute(art.Bundled(), layout.Full(w, h), nil, layout.FloorSeed(0))
	if !ok {
		tb.Fatalf("%dx%d must lay out", w, h)
	}
	return outside.WallOf(s)
}

// instant is hh:mm:ss on 2026-11-27, in UTC.
func instant(hh, mm, ss int) time.Time {
	return time.Date(2026, time.November, 27, hh, mm, ss, 0, time.UTC)
}

// at is m's timing at hh:mm:ss on 2026-11-27, in UTC.
func at(m clock.Motion, hh, mm, ss int) clock.Timing { return m.Timing(instant(hh, mm, ss)) }

// history is busy.Kept slices at share, the last ending at end.
func history(end time.Time, share float32) []busy.Slice {
	out := make([]busy.Slice, busy.Kept)
	for i := range out {
		out[i] = busy.Slice{Start: end.Add(-busy.SliceSpan * time.Duration(busy.Kept-i)), Busy: share}
	}
	return out
}

// momentOf is s seen at t from altitude, under the normal theme.
func momentOf(s sky.Sky, t clock.Timing, altitude float32) *sky.Moment {
	parts := &worldtest.Office().Parts
	m := sky.Resolve(s, theme.ByName("normal"), &parts.View, &parts.Light, altitude, t)
	return &m
}

// clearAt is the clear sky's moment at t, from the ground.
func clearAt(t clock.Timing) *sky.Moment { return momentOf(sky.At(t, sky.Clear), t, 0) }

// frame is the layer c draws over wall at t for cpu, under a clear sky.
func frame(c *Cache, wall outside.Wall, t clock.Timing, cpu []busy.Slice) *Layer {
	return c.Layer(&Input{Moment: clearAt(t), Wall: wall, CPU: cpu, View: officeView()})
}

// settled is the layer c draws over wall at t for cpu once no raster is missing:
// the frame repeated, at most 30 times.
func settled(tb testing.TB, c *Cache, wall outside.Wall, t clock.Timing, cpu []busy.Slice) *Layer {
	tb.Helper()
	return settledUnder(tb, c, &Input{Moment: clearAt(t), Wall: wall, CPU: cpu, View: officeView()})
}

// settledUnder is the layer c draws for in once no raster is missing: the frame
// repeated, at most 30 times.
func settledUnder(tb testing.TB, c *Cache, in *Input) *Layer {
	tb.Helper()
	for range 30 {
		l := c.Layer(in)
		if missing(c) == 0 {
			return l
		}
	}
	tb.Fatalf("after 30 frames, %d rasters are still missing", missing(c))
	return nil
}

// missing is how many of the masses c holds have no raster drawn yet.
func missing(c *Cache) int {
	n := 0
	for _, e := range c.entries {
		for _, r := range e.rasters {
			if r == nil {
				n++
			}
		}
	}
	return n
}

// cell is a column and a glass row.
type cell struct{ x, y int }

// cellsOf is the cells s's masses cover on wall's glass, in the slice's own
// frame: columns about its x, rows 0 <= row < GlassH() from the glass's top.
func cellsOf(wall outside.Wall, s busy.Slice) map[cell]bool {
	glassH := wall.GlassH()
	light := mixed(officeView().CitySky, 1, 0, 0)
	cells := map[cell]bool{}
	masses := massesOf(s, geometryOf(officeView(), wall.Axis(), glassH), 1)
	for i := range masses {
		r := light.draw(&masses[i], glassH)
		for j, b := range r.bands {
			x, y := r.x0+j%r.w, r.y0+j/r.w
			if b != none && y >= 0 && y < glassH {
				cells[cell{x, y}] = true
			}
		}
	}
	return cells
}

// laid is the cells p covers as its layer lays it: by absolute column and glass
// row, each with its band.
func laid(p *placed) map[cell]band {
	out := map[cell]band{}
	r := p.raster
	for j, b := range r.bands {
		if b != none {
			out[cell{p.col + r.x0 + j%r.w, r.y0 + j/r.w}] = b
		}
	}
	return out
}

// bySlice is l's masses by their slice's start, in Unix seconds, in laying order.
func bySlice(l *Layer) map[int64][]*placed {
	out := map[int64][]*placed{}
	if l == nil {
		return out
	}
	for i := range l.masses {
		p := &l.masses[i]
		out[p.start.Unix()] = append(out[p.start.Unix()], p)
	}
	return out
}

// colOf is the column the frame at t lays the slice starting at start at.
func colOf(axis layout.Span, t clock.Timing, start time.Time) int {
	return columnOf(axis, busy.Slice{Start: start}.Moment(), axisNow(t))
}
