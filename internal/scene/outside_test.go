package scene

import (
	"slices"
	"testing"
	"time"

	"tuios-office/internal/busy"
	"tuios-office/internal/refimg"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/outside"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/skyline"
	"tuios-office/internal/scene/theme"
)

// cpuAt is forty closed slices of share, the last ending at end truncated to the
// slice span.
func cpuAt(end time.Time, share float32) []busy.Slice {
	last := end.Truncate(busy.SliceSpan)
	out := make([]busy.Slice, 40)
	for i := range out {
		out[i] = busy.Slice{Start: last.Add(time.Duration(i-40) * busy.SliceSpan), Busy: share}
	}
	return out
}

func atmosphereInput(w, h int, now time.Time, cpu []busy.Slice) *Input {
	return &Input{
		Viewport: layout.Full(w, h),
		Theme:    theme.ByName("normal"),
		Timing:   clock.Full.Timing(now),
		Settled:  true,
		Scale:    1,
		CPU:      cpu,
	}
}

// cell is one glass cell of a window: its window, absolute place, glass row and color.
type cell struct {
	win, x, y, gy int
	c             pix.RGB
}

// cellsOf is every glass cell of the views the engine shows for in.
func cellsOf(tb testing.TB, e *Engine, in *Input) []cell {
	tb.Helper()
	ctx, _, ok := e.contextOf(in)
	if !ok {
		tb.Fatal("too small")
	}
	var out []cell
	for i := range ctx.Outside {
		ctx.Outside[i].Each(func(x, y, gy int, c pix.RGB) pix.RGB {
			out = append(out, cell{i, x, y, gy, c})
			return c
		})
	}
	return out
}

// differing is the glass rows (gy) where a and b differ.
func differing(t *testing.T, a, b []cell) []int {
	t.Helper()
	if len(a) != len(b) {
		t.Fatalf("%d cells against %d", len(a), len(b))
	}
	var rows []int
	for i := range a {
		if a[i] != b[i] && !slices.Contains(rows, a[i].gy) {
			rows = append(rows, a[i].gy)
		}
	}
	return rows
}

// glassHOf is the glass rows of the windows at the viewport.
func glassHOf(t *testing.T, e *Engine, in *Input) int {
	t.Helper()
	s, ok := e.layoutFor(in.Viewport, in.Floor)
	if !ok {
		t.Fatal("too small")
	}
	return outside.WallOf(s).GlassH()
}

func TestTheCityHoldsAcrossFramesAgentsAndAPause(t *testing.T) {
	e := testEngine(t)
	noon := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	first := atmosphereInput(140, 84, noon, nil)
	second := atmosphereInput(140, 84, noon.Add(time.Second), nil)
	second.Agents = refimg.SampleScene(noon, 12, 6)
	third := atmosphereInput(140, 84, noon, nil)
	clearRows := skyline.ClearRows(glassHOf(t, e, first))
	city := func(in *Input) []cell {
		var out []cell
		for _, c := range cellsOf(t, e, in) {
			if c.gy >= clearRows {
				out = append(out, c)
			}
		}
		return out
	}
	a := city(first)
	strips := map[*skyline.Strip]bool{}
	for _, in := range []*Input{first, second, third} {
		ctx, _, _ := e.contextOf(in)
		wall := outside.WallOf(ctx.Scene)
		strips[e.city.Strip(&skyline.Input{
			Pack: e.pack, RunW: wall.Run().Len(), GlassH: wall.GlassH(),
			Altitude: ctx.Moment.Altitude, Tones: &ctx.Moment.Tones, Theme: in.Theme,
		})] = true
	}
	if len(strips) != 1 {
		t.Errorf("the city was drawn %d times in three frames", len(strips))
	}
	if len(a) == 0 {
		t.Fatal("no city cells")
	}
	if !slices.Equal(a, city(second)) {
		t.Error("the city changed as agents came")
	}
	if !slices.Equal(a, city(third)) {
		t.Error("the city changed across a pause")
	}
}

func TestTheCloudsAreTheCPUs(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	none := cellsOf(t, e, atmosphereInput(140, 84, now, nil))
	full := cellsOf(t, e, atmosphereInput(140, 84, now, cpuAt(now, 1)))
	rows := differing(t, none, full)
	if len(rows) == 0 {
		t.Fatal("a full load draws no cloud")
	}
	for _, gy := range rows {
		if gy >= 6 {
			t.Errorf("a cloud reaches glass row %d", gy)
		}
	}
	idle := cellsOf(t, e, atmosphereInput(140, 84, now, cpuAt(now, 0)))
	if rows := differing(t, none, idle); len(rows) != 0 {
		t.Errorf("an idle machine draws cloud in rows %v", rows)
	}
}

func TestTheRoomsLightIgnoresTheClouds(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	render := func(cpu []busy.Slice) *pix.Buffer {
		f, ok := e.Render(atmosphereInput(140, 84, now, cpu))
		if !ok {
			t.Fatal("too small")
		}
		return f.Pixels
	}
	with, without := render(cpuAt(now, 1)), render(nil)
	s, _ := e.layoutFor(layout.Full(140, 84), 0)
	rows := layout.WindowRows(s.WallBandH())
	inGlass := func(x, y int) bool {
		for _, b := range s.WindowBays() {
			g := b.GlassBox(rows)
			if x >= g.X && x < g.Right() && y >= g.Y && y < g.Bottom() {
				return true
			}
		}
		return false
	}
	glassDiffers := false
	for y := range with.H() {
		for x := range with.W() {
			if with.At(x, y) == without.At(x, y) {
				continue
			}
			if !inGlass(x, y) {
				t.Fatalf("(%d,%d) outside the glass differs: %v against %v", x, y, with.At(x, y), without.At(x, y))
			}
			glassDiffers = true
		}
	}
	if !glassDiffers {
		t.Error("the clouds change no glass pixel")
	}
}

func TestEveryFloorShowsTheSameSky(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	cpu := cpuAt(now, 0.6)
	ground := atmosphereInput(140, 84, now, cpu)
	top := atmosphereInput(140, 84, now, cpu)
	top.Floor = 2
	sa, _ := e.layoutFor(ground.Viewport, 0)
	sb, _ := e.layoutFor(top.Viewport, 2)
	if outside.WallOf(sa).Axis() != outside.WallOf(sb).Axis() || outside.WallOf(sa).GlassH() != outside.WallOf(sb).GlassH() {
		t.Fatal("the floors' walls differ")
	}
	clearRows := skyline.ClearRows(outside.WallOf(sa).GlassH())
	var a, b []cell
	for _, c := range cellsOf(t, e, ground) {
		if c.gy < clearRows {
			a = append(a, c)
		}
	}
	for _, c := range cellsOf(t, e, top) {
		if c.gy < clearRows {
			b = append(b, c)
		}
	}
	if len(a) == 0 || !slices.Equal(a, b) {
		t.Error("the floors show different skies")
	}
}

// Review Focus 1: a pane at its least still shows its clouds.
func TestAPaneAtItsLeastShowsClouds(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	with := atmosphereInput(55, 46, now, cpuAt(now, 1))
	if rows := skyline.ClearRows(glassHOf(t, e, with)); rows != 5 {
		t.Fatalf("%d clear rows, the plan says 5", rows)
	}
	rows := differing(t, cellsOf(t, e, atmosphereInput(55, 46, now, nil)), cellsOf(t, e, with))
	if len(rows) == 0 {
		t.Fatal("a full load shows no cloud in the least pane")
	}
	for _, gy := range rows {
		if gy >= 5 {
			t.Errorf("a cloud reaches glass row %d", gy)
		}
	}
}

// BenchmarkRenderWithClouds is a 140x84 frame a Full tick on, with a full load's
// clouds and with no CPU history to measure them against.
func BenchmarkRenderWithClouds(b *testing.B) {
	for _, load := range []float32{1, -1} {
		name := "clouds"
		if load < 0 {
			name = "no-cpu"
		}
		b.Run(name, func(b *testing.B) {
			e := testEngine(b)
			start := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
			in := atmosphereInput(140, 84, start, nil)
			b.ReportAllocs()
			for i := range b.N {
				at := start.Add(time.Duration(i) * clock.FullTick)
				in.Timing = clock.Full.Timing(at)
				if load >= 0 {
					in.CPU = cpuAt(at, load)
				}
				if _, ok := e.Render(in); !ok {
					b.Fatal("too small")
				}
			}
		})
	}
}
