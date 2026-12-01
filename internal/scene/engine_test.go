package scene

import (
	"fmt"
	"image"
	"reflect"
	"slices"
	"sort"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/refimg"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/blueprint"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/floor"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/paint"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// testEngine is an engine that draws with the office theme's pack, its
// layouts parsed.
func testEngine(tb testing.TB) *Engine {
	tb.Helper()
	p := officeWorld().Pack
	if err := blueprint.Load(p); err != nil {
		tb.Fatal(err)
	}
	return NewEngine(p)
}

// reference is one image made by the snapshot tool (scripts/reference.sh),
// which draws at hour (plus sec seconds) on 2026-01-02 UTC with the default
// motion, Full: loops step every 125 ms.
type reference struct {
	name    string
	hour    int
	sec     int
	weather sky.Weather
	theme   string
	// agents is how many of the tool's sample cast sit in it, at its default of
	// sampleDesks desks a floor.
	agents int
	// maxMask is the most of the image referenceMask may cover.
	maxMask float64
}

var references = []reference{
	{"empty-day", 10, 0, sky.Clear, "normal", 0, 0.1374},
	{"empty-wide", 10, 0, sky.Clear, "normal", 0, 0.1612},
	{"empty-night", 22, 0, sky.Rain, "normal", 0, 0.1374},
	{"empty-dracula", 17, 0, sky.Overcast, "dracula", 0, 0.1374},
	{"empty-minute", 10, 1937, sky.Clear, "normal", 0, 0.1374},
	{"empty-small", 10, 0, sky.Clear, "normal", 0, 0.1025},
	{"empty-cyber", 22, 2711, sky.Snow, "cyberpunk", 0, 0.1612},
	{"agents-day", 10, 0, sky.Clear, "normal", 6, 0.1440},
	{"agents-night", 22, 0, sky.Rain, "normal", 6, 0.1440},
	{"agents-dracula", 17, 0, sky.Overcast, "dracula", 6, 0.1440},
	{"agents-wide", 10, 0, sky.Clear, "normal", 6, 0.1651},
	{"agents-cyber", 22, 2711, sky.Snow, "cyberpunk", 6, 0.1651},
}

// The office is under a clear sky whatever the clock says: an Input with no
// weather draws what one set to Clear does, and not what a rainy one does.
func TestTheOfficeIsUnderAClearSky(t *testing.T) {
	now := time.Date(2026, 1, 2, 22, 0, 0, 0, time.UTC)
	pixels := func(set func(*Input)) []pix.RGB {
		in := &Input{
			Viewport: layout.Full(168, 116),
			World:    officeWorld(),
			Theme:    worldtest.Variant("normal"),
			Timing:   clock.Full.Timing(now),
			Settled:  true,
			Scale:    1,
		}
		set(in)
		f, ok := testEngine(t).Render(in)
		if !ok {
			t.Fatal("too small")
		}
		return f.Pixels.Pix()
	}
	unset := pixels(func(*Input) {})
	if !slices.Equal(unset, pixels(func(in *Input) { in.weather = sky.Clear })) {
		t.Error("an Input with no weather differs from one under a clear sky")
	}
	if slices.Equal(unset, pixels(func(in *Input) { in.weather = sky.Rain })) {
		t.Error("an Input with no weather draws what rain does")
	}
}

func TestTheEngineFillsTheWindows(t *testing.T) {
	in := &Input{
		Viewport: layout.Full(140, 84),
		World:    officeWorld(),
		Theme:    worldtest.Variant("normal"),
		Timing:   clock.Full.Timing(time.Date(2026, 1, 2, 12, 0, 0, 0, time.UTC)),
		Settled:  true,
		Scale:    1,
	}
	ctx, _, ok := testEngine(t).contextOf(in)
	if !ok {
		t.Fatal("too small")
	}
	if len(ctx.Outside) != len(ctx.Scene.WindowBays()) || len(ctx.Outside) == 0 {
		t.Fatalf("%d views for %d windows", len(ctx.Outside), len(ctx.Scene.WindowBays()))
	}
	tones := &ctx.Moment.Tones
	want := tones.GlassZenith.Mix(tones.GlassHorizon, 0)
	v := &ctx.Outside[0]
	top := v.Glass().Y
	n := 0
	v.Each(func(_, y, _ int, c pix.RGB) pix.RGB {
		if y == top {
			n++
			if c != want {
				t.Errorf("top glass row shows %v, want %v", c, want)
			}
		}
		return c
	})
	if n == 0 {
		t.Error("no top glass row")
	}
}

// sampleDesks is the snapshot tool's default --max-desks.
const sampleDesks = 12

func (r reference) input(w, h int) *Input {
	now := time.Date(2026, 1, 2, r.hour, 0, r.sec, 0, time.UTC)
	in := &Input{
		Viewport: layout.Full(w, h),
		World:    officeWorld(),
		Theme:    worldtest.Variant(r.theme),
		Timing:   clock.Full.Timing(now),
		weather:  r.weather,
		Settled:  true,
		Scale:    1,
	}
	if r.agents > 0 {
		in.Agents = refimg.SampleScene(now, sampleDesks, r.agents)
	}
	return in
}

// rendered draws r at the size of its image.
func rendered(t *testing.T, e *Engine, r reference) (Frame, *pix.Buffer) {
	t.Helper()
	want, err := refimg.Load(refimg.Path(r.name + ".png"))
	if err != nil {
		t.Fatal(err)
	}
	f, ok := e.Render(r.input(want.W(), want.H()))
	if !ok {
		t.Fatalf("%s: %dx%d too small", r.name, want.W(), want.H())
	}
	return f, want
}

// referenceMask is what the comparison leaves out of in's frame: the sky the
// windows show, which the snapshots draw with their own weather and clouds, and
// the floor indicator and the badges, which the terminal writes its text over.
// The windows' frames are compared, and so is every glass pixel something opaque
// hangs in front of: the clock and the wall decor.
func referenceMask(t *testing.T, e *Engine, in *Input) []image.Rectangle {
	t.Helper()
	ctx, _, ok := e.contextOf(in)
	if !ok {
		t.Fatal("too small")
	}
	s := ctx.Scene
	// A pixel that shows the glass at all differs between two colors of it.
	onBlack, onWhite := paintedOverGlass(ctx, pix.RGB{}), paintedOverGlass(ctx, pix.RGB{R: 255, G: 255, B: 255})
	var mask []image.Rectangle
	rows := layout.WindowRows(officeRoom(), s.WallBandH())
	size := func(b layout.WindowBay) layout.Size { return layout.Size{W: b.W, H: rows.Len()} }
	bays, transom := s.WindowBays(), ctx.Parts.Window.Frame.TransomPct
	for i, pane := range s.WindowPanes() {
		shows := func(x, y int) bool {
			return !layout.WindowFrame(officeRoom(), transom, x-bays[i].X, y-rows.Start, size(bays[i])) && onBlack.At(x, y) != onWhite.At(x, y)
		}
		for y := pane.Y; y < pane.Y+pane.H; y++ {
			start := -1
			for x := pane.X; x <= pane.X+pane.W; x++ {
				glass := x < pane.X+pane.W && shows(x, y)
				switch {
				case glass && start < 0:
					start = x
				case !glass && start >= 0:
					mask = append(mask, image.Rect(start, y, x, y+1))
					start = -1
				}
			}
		}
	}
	for _, b := range []layout.Bounds{s.FloorIndicator()} {
		mask = append(mask, image.Rect(b.X, b.Y, b.X+b.W, b.Y+b.H))
	}
	return append(mask, badgeCells(t, ctx)...)
}

// referenceSignPanel is where the snapshots' neon sign stood: the office's wall
// sign at the north-west corner inside the insets, 30 by 8. This office no
// longer draws it.
func referenceSignPanel(s *layout.Scene) layout.Bounds {
	return layout.Bounds{X: s.Inner.X + 1, Y: s.Inner.Y + 1, W: 30, H: 8}
}

// signLightMask is where the snapshots' neon sign threw its light, which this
// office no longer draws: the panel's halo, its reach each way. The exact
// comparisons leave it out, so that the sky and the text's mask (referenceMask)
// stays as narrow as it was.
func signLightMask(s *layout.Scene) []image.Rectangle {
	panel := referenceSignPanel(s)
	const reach = 7 // the office's old halo radius
	x0, y0 := max(panel.X-reach, 0), max(panel.Y-reach, 0)
	return []image.Rectangle{image.Rect(x0, y0, panel.Right()+reach, panel.Bottom()+reach)}
}

// paintedOverGlass is ctx's frame with bare glass of one color: the outside the
// windows show is left out, so that every glass pixel the mask covers is one that
// shows the glass.
func paintedOverGlass(ctx *paint.Context, glass pix.RGB) *pix.Buffer {
	c := *ctx
	c.Outside = nil
	c.Moment.Tones.GlassZenith = glass
	buf := pix.NewBuffer(c.Scene.BufW, c.Scene.BufH, pix.RGB{})
	paint.Frame(&c, buf)
	return buf
}

// maskShare is the share of w x h pixels mask covers.
func maskShare(mask []image.Rectangle, w, h int) float64 {
	n := 0
	for y := range h {
		for x := range w {
			if slices.ContainsFunc(mask, image.Pt(x, y).In) {
				n++
			}
		}
	}
	return float64(n) / float64(w*h)
}

// What is left out stays what the sky and the terminal's text cover: a mask that
// grows hides a fixture.
func TestTheMaskStaysNarrow(t *testing.T) {
	e := testEngine(t)
	for _, r := range references {
		t.Run(r.name, func(t *testing.T) {
			f, want := rendered(t, e, r)
			mask := referenceMask(t, e, r.input(want.W(), want.H()))
			got := maskShare(mask, f.Pixels.W(), f.Pixels.H())
			t.Logf("mask share %.5f", got)
			if got > r.maxMask {
				t.Errorf("mask covers %.5f of the image, at most %.5f", got, r.maxMask)
			}
		})
	}
}

// The spec's bar. It is weak at night, when most of the office is dark and alike:
// empty-night painted an hour late still passes. TestMatchesReferenceExactly is
// the test doing the work.
func TestMatchesReference(t *testing.T) {
	e := testEngine(t)
	for _, r := range references {
		t.Run(r.name, func(t *testing.T) {
			f, want := rendered(t, e, r)
			rep := refimg.Compare(f.Pixels, want, referenceMask(t, e, r.input(want.W(), want.H())), 3)
			t.Logf("%d of %d pixels within 3", rep.Within, rep.Compared)
			if rep.Share() < 0.98 {
				t.Errorf("share %.4f, want 0.98; worst %v", rep.Share(), rep.Worst)
			}
		})
	}
}

// The spec's bar is TestMatchesReference's 98% within 3. The painter is exact
// today, so this one holds it there: any drift shows as a failure here first.
// Where the snapshots' neon sign lit the wall, which this office no longer draws,
// its old light is left out too.
func TestMatchesReferenceExactly(t *testing.T) {
	e := testEngine(t)
	for _, r := range references {
		t.Run(r.name, func(t *testing.T) {
			f, want := rendered(t, e, r)
			mask := append(referenceMask(t, e, r.input(want.W(), want.H())), signLightMask(f.Layout)...)
			rep := refimg.Compare(f.Pixels, want, mask, 0)
			if rep.Share() != 1 {
				t.Errorf("share %.6f (%d of %d); worst %v", rep.Share(), rep.Within, rep.Compared, rep.Worst)
			}
		})
	}
}

func inputAt(w, h int) *Input { return references[0].input(w, h) }

func TestScaleAndCrop(t *testing.T) {
	e := testEngine(t)
	base, _ := e.Render(inputAt(168, 116))

	in := inputAt(168, 116)
	in.Scale = 2
	big, ok := e.Render(in)
	if !ok {
		t.Fatal("scale 2 failed")
	}
	if big.Pixels.W() != 336 || big.Pixels.H() != 232 {
		t.Fatalf("scaled size %dx%d", big.Pixels.W(), big.Pixels.H())
	}
	for y := range big.Pixels.H() {
		for x := range big.Pixels.W() {
			if got, want := big.Pixels.At(x, y), base.Pixels.At(x/2, y/2); got != want {
				t.Fatalf("(%d,%d) is %v, want %v", x, y, got, want)
			}
		}
	}
	if big.Layout != base.Layout {
		t.Error("the layout is not the unscaled one")
	}

	in.Crop = image.Rect(31, 17, 90, 60)
	part, _ := e.Render(in)
	checkCrop(t, part.Pixels, big.Pixels, in.Crop)

	in.Crop = image.Rect(300, 200, 400, 300)
	edge, _ := e.Render(in)
	checkCrop(t, edge.Pixels, big.Pixels, image.Rect(300, 200, 336, 232))
}

func checkCrop(t *testing.T, got, scaled *pix.Buffer, want image.Rectangle) {
	t.Helper()
	if got.W() != want.Dx() || got.H() != want.Dy() {
		t.Fatalf("crop is %dx%d, want %dx%d", got.W(), got.H(), want.Dx(), want.Dy())
	}
	for y := range got.H() {
		for x := range got.W() {
			if g, w := got.At(x, y), scaled.At(want.Min.X+x, want.Min.Y+y); g != w {
				t.Fatalf("crop (%d,%d) is %v, want %v", x, y, g, w)
			}
		}
	}
}

// Only the zero rectangle means everything: a camera that asks for nothing gets
// nothing.
func TestAnEmptyCropIsAnEmptyFrame(t *testing.T) {
	e := testEngine(t)
	in := inputAt(168, 116)
	whole, _ := e.Render(in)
	for _, scale := range []int{1, 2} {
		in.Scale = scale
		for _, crop := range []image.Rectangle{
			{Min: image.Pt(10, 10), Max: image.Pt(10, 20)},         // no width
			{Min: image.Pt(10, 10), Max: image.Pt(20, 10)},         // no height
			{Min: image.Pt(20, 20), Max: image.Pt(10, 10)},         // inside out
			{Min: image.Pt(5, 5), Max: image.Pt(5, 5)},             // a point
			{Min: image.Pt(1000, 1000), Max: image.Pt(1010, 1010)}, // past the frame
			{Min: image.Pt(-20, -20), Max: image.Pt(-10, -10)},     // before the frame
		} {
			in.Crop = crop
			f, ok := e.Render(in)
			if !ok || f.Layout != whole.Layout {
				t.Errorf("scale %d, crop %v: ok %v, layout %p, want the usual one", scale, crop, ok, f.Layout)
			}
			if f.Pixels.W() != 0 || f.Pixels.H() != 0 {
				t.Errorf("scale %d, crop %v: %dx%d pixels, want none", scale, crop, f.Pixels.W(), f.Pixels.H())
			}
		}
		in.Crop = image.Rectangle{}
		if f, _ := e.Render(in); f.Pixels.W() != 168*scale || f.Pixels.H() != 116*scale {
			t.Errorf("scale %d, zero crop: %dx%d, want everything", scale, f.Pixels.W(), f.Pixels.H())
		}
	}
}

func TestACropIsClippedAtTheFramesOrigin(t *testing.T) {
	e := testEngine(t)
	in := inputAt(168, 116)
	in.Scale = 2
	big, _ := e.Render(in)
	in.Crop = image.Rect(-10, -5, 20, 15)
	part, _ := e.Render(in)
	checkCrop(t, part.Pixels, big.Pixels, image.Rect(0, 0, 20, 15))
}

func TestAScaleBelowOneIsOne(t *testing.T) {
	e := testEngine(t)
	base, _ := e.Render(inputAt(168, 116))
	for _, scale := range []int{0, -1, -7} {
		in := inputAt(168, 116)
		in.Scale = scale
		f, ok := e.Render(in)
		if !ok || f.Pixels.W() != 168 || f.Pixels.H() != 116 || !slices.Equal(f.Pixels.Pix(), base.Pixels.Pix()) {
			t.Errorf("scale %d: ok %v, %dx%d, want the frame of scale 1", scale, ok, f.Pixels.W(), f.Pixels.H())
		}
		in.Crop = image.Rect(31, 17, 90, 60)
		part, _ := e.Render(in)
		checkCrop(t, part.Pixels, base.Pixels, in.Crop)
	}
}

func TestSameInputSameFrame(t *testing.T) {
	in := references[4].input(168, 116)
	a, _ := testEngine(t).Render(in)
	b, _ := testEngine(t).Render(in)
	for i, c := range a.Pixels.Pix() {
		if c != b.Pixels.Pix()[i] {
			t.Fatalf("pixel %d differs: %v and %v", i, c, b.Pixels.Pix()[i])
		}
	}
}

func TestTooSmall(t *testing.T) {
	if _, ok := testEngine(t).Render(inputAt(10, 10)); ok {
		t.Fatal("a 10x10 viewport rendered")
	}
}

func TestLayoutIsReused(t *testing.T) {
	e := testEngine(t)
	a, _ := e.Render(inputAt(168, 116))
	b, _ := e.Render(inputAt(168, 116))
	if a.Layout != b.Layout {
		t.Fatal("two renders at one size laid out twice")
	}
	other := inputAt(168, 116)
	other.Floor = 1
	c, _ := e.Render(other)
	if c.Layout == a.Layout {
		t.Fatal("another floor shares the layout")
	}
	if d, _ := e.Render(inputAt(168, 116)); d.Layout != a.Layout {
		t.Fatal("switching floors dropped the first floor's layout")
	}
}

func TestResizingKeepsTheCacheBounded(t *testing.T) {
	e := testEngine(t)
	for i := range 200 {
		in := inputAt(100+i, 60+i%7*2)
		in.Floor = i % 3
		if _, ok := e.Render(in); !ok {
			t.Fatalf("%d: too small", i)
		}
		if n := len(e.layouts); n > layoutCacheSize {
			t.Fatalf("%d layouts cached after %d renders, limit %d", n, i+1, layoutCacheSize)
		}
	}
	if len(e.layouts) != layoutCacheSize {
		t.Fatalf("%d layouts cached, want %d", len(e.layouts), layoutCacheSize)
	}
}

// A capacity sweep lays out every floor, outside the engine: the floors it draws
// keep their layouts.
func TestACapacitySweepKeepsTheLayoutsOfTheFloorsShown(t *testing.T) {
	e := testEngine(t)
	var shown [layoutCacheSize]*layout.Scene
	draw := func(i int) *layout.Scene {
		in := inputAt(168, 116)
		in.Floor = i
		f, ok := e.Render(in)
		if !ok {
			t.Fatalf("floor %d: too small", i)
		}
		return f.Layout
	}
	for i := range shown {
		shown[i] = draw(i)
	}
	caps := floor.Capacities(e.Pack(), layout.Full(168, 116), 0, "")
	for i, l := range shown {
		if draw(i) != l {
			t.Errorf("floor %d was laid out again", i)
		}
		if got, want := caps[i], len(l.HomeDesks); got != want {
			t.Errorf("floor %d seats %d, its layout has %d desks", i, got, want)
		}
	}
}

// The engine draws the layout the input names, and keeps each layout's floor
// apart: the office with no layout chosen drawn again after another is the
// same, from the same layout it was first drawn from.
func TestTheEngineDrawsTheChosenLayout(t *testing.T) {
	e := testEngine(t)
	draw := func(name string) Frame {
		t.Helper()
		in := inputAt(168, 116)
		in.Layout = name
		f, ok := e.Render(in)
		if !ok {
			t.Fatalf("layout %q: too small", name)
		}
		return f
	}
	none := draw("")
	first := slices.Clone(none.Pixels.Pix())
	open := draw("open-floor")
	if slices.Equal(first, open.Pixels.Pix()) || open.Layout == none.Layout {
		t.Error("open-floor draws the office with no layout chosen")
	}
	again := draw("")
	if again.Layout != none.Layout {
		t.Error("the office with no layout chosen was laid out again")
	}
	if !slices.Equal(first, again.Pixels.Pix()) {
		t.Error("the office with no layout chosen drawn after open-floor differs from the first frame")
	}
}

func TestAltitudeCountsTheFloorAlone(t *testing.T) {
	for _, tc := range []struct {
		floor int
		want  float32
	}{{-1, 0}, {0, 0}, {1, 1.0 / 9}, {3, 3.0 / 9}, {9, 1}, {12, 1}} {
		if got := altitude(tc.floor); got != tc.want {
			t.Errorf("floor %d: %v, want %v", tc.floor, got, tc.want)
		}
	}
}

// The plan's figure is under 5 ms a frame with 24 agents.
func BenchmarkRender(b *testing.B) {
	for _, n := range []int{0, 24} {
		b.Run(fmt.Sprintf("agents-%d", n), func(b *testing.B) {
			e := testEngine(b)
			in := inputAt(226, 148)
			start := time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)
			if n > 0 {
				in.Agents = refimg.SampleScene(start, n, n)
			}
			b.ReportAllocs()
			drawn := 0
			for i := range b.N {
				in.Timing = clock.Full.Timing(start.Add(time.Duration(i) * clock.FullTick))
				f, ok := e.Render(in)
				if !ok {
					b.Fatal("too small")
				}
				drawn = len(f.Placements)
			}
			b.ReportMetric(float64(drawn), "figures")
		})
	}
}

// The sky sees the floor from its own height: the highest floor an office can
// have is the top of the sky's scale, whoever has a desk where.
func TestMomentOfSeesTheFloorsAltitude(t *testing.T) {
	top := seated("top", 0, agent.IdleActivity())
	top.Desk.Floor = 4
	five := peopled(top)
	for _, tc := range []struct {
		name   string
		floor  int
		agents *agent.Scene
		want   float32
	}{
		{"floor 2 of 5", 1, five, 1.0 / 9},
		{"the top of 5", 4, five, 4.0 / 9},
		{"the ground of 5", 0, five, 0},
		{"nobody", 0, nil, 0},
		{"floor 2 of nobody's", 1, nil, 1.0 / 9},
		{"floor 10 over 5", 9, five, 1},
	} {
		in := inputAt(168, 116)
		in.Floor, in.Agents = tc.floor, tc.agents
		if got := momentOf(in).Altitude; got != tc.want {
			t.Errorf("%s: altitude %v, want %v", tc.name, got, tc.want)
		}
	}
}

// dump writes v and everything it reaches, unexported fields included.
func dump(sb *strings.Builder, v reflect.Value, seen map[uintptr]bool) {
	switch v.Kind() { //nolint:exhaustive // every kind not listed prints itself
	case reflect.Pointer:
		if v.IsNil() {
			sb.WriteString("nil")
			return
		}
		if seen[v.Pointer()] {
			sb.WriteString("<seen>")
			return
		}
		seen[v.Pointer()] = true
		sb.WriteString("&")
		dump(sb, v.Elem(), seen)
	case reflect.Interface:
		if v.IsNil() {
			sb.WriteString("nil")
			return
		}
		fmt.Fprintf(sb, "%s:", v.Elem().Type())
		dump(sb, v.Elem(), seen)
	case reflect.Struct:
		sb.WriteString("{")
		for _, field := range v.Fields() {
			dump(sb, field, seen)
			sb.WriteString(",")
		}
		sb.WriteString("}")
	case reflect.Slice, reflect.Array:
		sb.WriteString("[")
		for i := range v.Len() {
			dump(sb, v.Index(i), seen)
			sb.WriteString(",")
		}
		sb.WriteString("]")
	case reflect.Map:
		var parts []string
		for _, k := range v.MapKeys() {
			var kb, vb strings.Builder
			dump(&kb, k, seen)
			dump(&vb, v.MapIndex(k), seen)
			parts = append(parts, kb.String()+"="+vb.String())
		}
		sort.Strings(parts)
		sb.WriteString("map" + strings.Join(parts, ";"))
	case reflect.Func, reflect.Chan, reflect.UnsafePointer:
		fmt.Fprintf(sb, "%s", v.Type())
	default:
		fmt.Fprintf(sb, "%v", v)
	}
}

func dumped(s *layout.Scene) string {
	var sb strings.Builder
	dump(&sb, reflect.ValueOf(s), map[uintptr]bool{})
	return sb.String()
}

func TestRenderingLeavesTheCachedLayoutAlone(t *testing.T) {
	e := testEngine(t)
	first, _ := e.Render(references[0].input(168, 116))
	before := dumped(first.Layout)
	if len(before) < 1000 {
		t.Fatalf("dump is only %d bytes", len(before))
	}
	for _, r := range references {
		in := r.input(168, 116)
		in.Scale = 2
		f, ok := e.Render(in)
		if !ok || f.Layout != first.Layout {
			t.Fatalf("%s: layout not reused", r.name)
		}
		if dumped(f.Layout) != before {
			t.Fatalf("%s: rendering changed the cached layout", r.name)
		}
	}
}

// A figure's bounds are its frame's size from its top-left pixel.
func TestFigureBounds(t *testing.T) {
	p := officeWorld().Pack
	fr := p.Piece(art.Typing).FrameAt(0)
	got := NewEngine(p).FigureBounds(figure.Placement{Piece: art.Typing, Frame: 0, TopLeft: layout.Point{X: 10, Y: 20}})
	if want := image.Rect(10, 20, 10+fr.W(), 20+fr.H()); got != want || got.Empty() {
		t.Errorf("FigureBounds = %v, want %v", got, want)
	}
}
