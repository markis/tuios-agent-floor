package scene

import (
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/busy"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/world/worldtest"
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
		World:    officeWorld(),
		Theme:    worldtest.Variant("normal"),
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

// glassHOf is the glass rows of the windows at the viewport.
func glassHOf(t *testing.T, e *Engine, in *Input) int {
	t.Helper()
	s, ok := e.layoutFor("", in.Viewport, in.Floor)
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
	clearRows := skyline.ClearRows(&officeWorld().Parts.View, glassHOf(t, e, first))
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
			Altitude: ctx.Moment.Altitude, Tones: &ctx.Moment.Tones, Theme: in.Theme, View: &in.World.Parts.View,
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

// stripOf is the city the engine draws in's frame with: the frame drawn, then
// the strip its cache holds for that frame.
func stripOf(t *testing.T, e *Engine, in *Input) *skyline.Strip {
	t.Helper()
	ctx, _, ok := e.contextOf(in)
	if !ok {
		t.Fatal("too small")
	}
	strip, _ := e.outsideOf(in, ctx.Scene, &ctx.Moment).City.(*skyline.Strip)
	if strip == nil {
		t.Fatal("no city")
	}
	return strip
}

// Review focus 5: two frames of one variant draw the city strip once, for each
// of the office theme's variants, asked of the world by name each frame as a
// caller would; the next variant draws its own.
func TestOneVariantReusesTheCityStrip(t *testing.T) {
	e := testEngine(t)
	w := officeWorld()
	noon := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	var last *skyline.Strip
	for _, variant := range w.Variants {
		strips := make([]*skyline.Strip, 0, 2)
		for _, now := range []time.Time{noon, noon.Add(time.Second)} {
			in := atmosphereInput(140, 84, now, nil)
			th, ok := w.Variant(variant.Name)
			if !ok {
				t.Fatalf("the office theme has no variant %s", variant.Name)
			}
			in.Theme = th
			strips = append(strips, stripOf(t, e, in))
		}
		if strips[0] != strips[1] {
			t.Errorf("two frames of %s drew the city twice", variant.Name)
		}
		if strips[0] == last {
			t.Errorf("%s showed the city of the variant before it", variant.Name)
		}
		last = strips[1]
	}
}

// A floor's city stands as it is when the building grows over it or shrinks
// back: the first desk taken upstairs changes nothing in the view from below.
func TestAFloorsCityHoldsAsTheBuildingGrowsOverIt(t *testing.T) {
	e := testEngine(t)
	noon := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	on := func(name string, floor int) *agent.Slot {
		sl := seated(name, 0, agent.IdleActivity())
		sl.Desk.Floor = floor
		return sl
	}
	in := func(slots ...*agent.Slot) *Input {
		i := atmosphereInput(140, 84, noon, nil)
		i.Floor, i.Agents = 1, peopled(slots...)
		return i
	}
	two := cellsOf(t, e, in(on("a", 0), on("b", 1)))
	three := cellsOf(t, e, in(on("a", 0), on("b", 1), on("c", 2)))
	back := cellsOf(t, e, in(on("a", 0), on("b", 1)))
	if len(two) == 0 {
		t.Fatal("no glass cells")
	}
	if !slices.Equal(two, three) {
		t.Error("floor 1's city changed when floor 2 took its first desk")
	}
	if !slices.Equal(two, back) {
		t.Error("floor 1's city changed when floor 2 emptied")
	}
}

// pixelsOf is the frame the engine renders for in.
func pixelsOf(tb testing.TB, e *Engine, in *Input) *pix.Buffer {
	tb.Helper()
	f, ok := e.Render(in)
	if !ok {
		tb.Fatal("too small")
	}
	return f.Pixels
}

// The clouds as the frame shows them, the sign hung: a full load's stay over the
// city and east of the sign, and an idle machine's frame is a clear sky's. At
// 140x84 the sign hangs over every clear row; at 168x116 the clear sky runs on
// below it, in the first window, which shows no cloud either.
func TestTheCloudsAreTheCPUs(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	for _, size := range [][2]int{{140, 84}, {168, 116}} {
		w, h := size[0], size[1]
		none := pixelsOf(t, e, atmosphereInput(w, h, now, nil))
		full := pixelsOf(t, e, atmosphereInput(w, h, now, cpuAt(now, 1)))
		s, _ := e.layoutFor("", layout.Full(w, h), 0)
		wall, sign := outside.WallOf(s), s.BoardPanel()
		clearRows := skyline.ClearRows(&officeWorld().Parts.View, wall.GlassH())
		clouded := 0
		for y := range full.H() {
			for x := range full.W() {
				if full.At(x, y) == none.At(x, y) {
					continue
				}
				clouded++
				if gy := y - wall.GlassTop(); gy < 0 || gy >= clearRows {
					t.Errorf("%dx%d: (%d,%d) differs, glass row %d, outside the clear sky's %d rows", w, h, x, y, gy, clearRows)
				}
				if x >= sign.X && x < sign.Right() {
					t.Errorf("%dx%d: (%d,%d) differs, in a column the sign covers (%d..%d)", w, h, x, y, sign.X, sign.Right()-1)
				}
			}
		}
		if clouded == 0 {
			t.Fatalf("%dx%d: a full load draws no cloud", w, h)
		}
		if idle := pixelsOf(t, e, atmosphereInput(w, h, now, cpuAt(now, 0))); !slices.Equal(idle.Pix(), none.Pix()) {
			t.Errorf("%dx%d: an idle machine's frame is not a clear sky's", w, h)
		}
	}
}

// The sign hides no cloud: at every size, the clouds' axis starts east of it, and
// the windows' views (drawn before the sign is hung) show no cloud in a column it
// covers, though at 168x116 the clear sky runs on below it.
func TestNoCloudHidesBehindTheSign(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	for _, size := range [][2]int{{80, 60}, {140, 84}, {168, 116}} {
		s, _ := e.layoutFor("", layout.Full(size[0], size[1]), 0)
		wall, sign := outside.WallOf(s), s.BoardPanel()
		clearRows := skyline.ClearRows(&officeWorld().Parts.View, wall.GlassH())
		none := cellsOf(t, e, atmosphereInput(size[0], size[1], now, nil))
		full := cellsOf(t, e, atmosphereInput(size[0], size[1], now, cpuAt(now, 1)))
		if len(none) != len(full) {
			t.Fatalf("%dx%d: %d cells against %d", size[0], size[1], len(none), len(full))
		}
		clouded := 0
		for i, c := range full {
			if c == none[i] || c.gy >= clearRows {
				continue
			}
			clouded++
			if c.x >= sign.X && c.x < sign.Right() {
				t.Errorf("%dx%d: a cloud at (%d,%d), in a column the sign covers (%d..%d)", size[0], size[1], c.x, c.y, sign.X, sign.Right()-1)
			}
		}
		if clouded == 0 {
			t.Errorf("%dx%d: a full load shows no cloud", size[0], size[1])
		}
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
	s, _ := e.layoutFor("", layout.Full(140, 84), 0)
	rows := layout.WindowRows(officeRoom(), s.WallBandH())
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
	sa, _ := e.layoutFor("", ground.Viewport, 0)
	sb, _ := e.layoutFor("", top.Viewport, 2)
	if outside.WallOf(sa).Axis() != outside.WallOf(sb).Axis() || outside.WallOf(sa).GlassH() != outside.WallOf(sb).GlassH() {
		t.Fatal("the floors' walls differ")
	}
	clearRows := skyline.ClearRows(&officeWorld().Parts.View, outside.WallOf(sa).GlassH())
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

// A still image shows the sky a live frame shows once its clouds have filled in:
// a settled frame draws at once every mass that live frames draw a few at a time.
func TestASettledFrameShowsTheFilledInSky(t *testing.T) {
	// five seconds after the newest slice closed, so it has grown whole live too
	now := time.Date(2026, 11, 27, 12, 0, 5, 0, time.UTC)
	still := atmosphereInput(226, 148, now, cpuAt(now, 1))
	live := atmosphereInput(226, 148, now, cpuAt(now, 1))
	live.Settled = false
	want := cellsOf(t, testEngine(t), still)
	e := testEngine(t)
	if slices.Equal(cellsOf(t, e, live), want) {
		t.Fatal("premise: a live frame's first sky is already whole")
	}
	// 120 masses, the newest slice's 3 and 12 more a frame: whole by the tenth frame
	for range 9 {
		cellsOf(t, e, live)
	}
	if !slices.Equal(cellsOf(t, e, live), want) {
		t.Error("the settled frame's sky is not the live one's once it filled in")
	}
}

// Review Focus 1: a pane at its least has one window, whose glass ends under the
// sign. With no sky east of the sign its clouds' axis is empty, and its frame is
// the same whatever the CPU.
func TestAPaneAtItsLeastShowsNoClouds(t *testing.T) {
	e := testEngine(t)
	now := time.Date(2026, 11, 27, 12, 0, 0, 0, time.UTC)
	with := atmosphereInput(55, 46, now, cpuAt(now, 1))
	if rows := skyline.ClearRows(&officeWorld().Parts.View, glassHOf(t, e, with)); rows != 5 {
		t.Fatalf("%d clear rows, the plan says 5", rows)
	}
	s, _ := e.layoutFor("", with.Viewport, 0)
	if axis := outside.WallOf(s).Axis(); !axis.Empty() {
		t.Fatalf("premise: the axis is %v, want none east of the sign %v", axis, s.BoardPanel())
	}
	if !slices.Equal(pixelsOf(t, e, with).Pix(), pixelsOf(t, e, atmosphereInput(55, 46, now, nil)).Pix()) {
		t.Error("a full load changes the frame of the least pane")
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
