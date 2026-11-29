package paint

import (
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/room"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/tally"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

var (
	// carpetTan is a floor no fixture is drawn in.
	carpetTan = pix.RGB{R: 150, G: 110, B: 72}
	// blank is a buffer nothing has painted.
	blank = pix.RGB{R: 1, G: 2, B: 3}
)

func testPack(tb testing.TB) *art.Pack {
	tb.Helper()
	return worldtest.Office().Pack
}

func normal() *theme.Theme { return worldtest.Variant("normal") }

// atHour is local hour h on a day no holiday touches.
func atHour(h int) time.Time { return time.Date(2026, 1, 2, h, 0, 0, 0, time.UTC) }

func atMS(ms int64) time.Time { return time.UnixMilli(ms).UTC() }

func office(tb testing.TB, w, h int) *layout.Scene {
	tb.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(w, h), nil, 0)
	if !ok {
		tb.Fatalf("%dx%d must lay out", w, h)
	}
	return s
}

// offices is sizes by seeds that between them place every fixture kind
// (layout/roster/tests.rs, offices).
func offices(tb testing.TB) []*layout.Scene {
	tb.Helper()
	var out []*layout.Scene
	for _, wh := range [][2]int{{96, 60}, {160, 120}, {192, 158}, {240, 160}, {320, 180}} {
		for seed := range uint64(12) {
			if s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(wh[0], wh[1]), nil, seed); ok {
				out = append(out, s)
			}
		}
	}
	return out
}

// momentAt is the moment at now under weather w.
func momentAt(th *theme.Theme, now time.Time, w sky.Weather) sky.Moment {
	timing := clock.Full.Timing(now)
	parts := &worldtest.Office().Parts
	return sky.Resolve(sky.At(timing, w), th, &parts.View, &parts.Light, 0, timing)
}

// emptyOffice is s as Frame paints it at now under weather w: the settled light
// of a floor with nobody in it.
func emptyOffice(tb testing.TB, s *layout.Scene, th *theme.Theme, now time.Time, w sky.Weather) *Context {
	tb.Helper()
	parts, signals := &worldtest.Office().Parts, &worldtest.Office().Signals
	indoor, neon := room.Settled(&parts.Sign, &parts.Light, signals, tally.Counts{}, false, clock.Full.Timing(now))
	return litOffice(tb, s, th, now, w, &light.Inputs{IndoorScale: indoor, Neon: neon})
}

// litOffice is emptyOffice under the room's light in.
func litOffice(tb testing.TB, s *layout.Scene, th *theme.Theme, now time.Time, w sky.Weather, in *light.Inputs) *Context {
	tb.Helper()
	timing, m, pack := clock.Full.Timing(now), momentAt(th, now, w), testPack(tb)
	in.Beat = timing.Beat
	parts := &worldtest.Office().Parts
	in.Light, in.Sign, in.Signals = &parts.Light, &parts.Sign, &worldtest.Office().Signals
	return &Context{
		Scene: s, Pack: pack, Theme: th, Parts: parts, Signals: officeSignals(), Moment: m, Lights: light.Of(s, &m, pack, in), Timing: timing,
	}
}

func painted(ctx *Context) *pix.Buffer {
	buf := pix.NewBuffer(ctx.Scene.BufW, ctx.Scene.BufH, black)
	Frame(ctx, buf)
	return buf
}

// expectEqual fails unless the buffers are equal pixel for pixel.
func expectEqual(t *testing.T, what string, got, want *pix.Buffer) {
	t.Helper()
	if got.W() != want.W() || got.H() != want.H() {
		t.Fatalf("%s: %dx%d, want %dx%d", what, got.W(), got.H(), want.W(), want.H())
	}
	for y := range want.H() {
		for x := range want.W() {
			if g, w := got.At(x, y), want.At(x, y); g != w {
				t.Fatalf("%s: (%d,%d) is %v, want %v", what, x, y, g, w)
			}
		}
	}
}

// paintedBox is the box of pixels that differ from bg; false where none does.
func paintedBox(buf *pix.Buffer, bg pix.RGB) (layout.Bounds, bool) {
	x0, y0, x1, y1 := buf.W(), buf.H(), -1, -1
	for y := range buf.H() {
		for x := range buf.W() {
			if buf.At(x, y) != bg {
				x0, y0, x1, y1 = min(x0, x), min(y0, y), max(x1, x), max(y1, y)
			}
		}
	}
	if x1 < 0 {
		return layout.Bounds{}, false
	}
	return layout.Bounds{X: x0, Y: y0, W: x1 - x0 + 1, H: y1 - y0 + 1}, true
}

// Every weather, by day and night, in each theme in turn.
func TestPaintingTwiceGivesEqualPixels(t *testing.T) {
	s := office(t, 240, 160)
	i := 0
	for _, hour := range []int{3, 7, 12, 19} {
		for w := sky.Clear; w <= sky.Smog; w++ {
			ctx := emptyOffice(t, s, worldtest.Variants()[i%len(worldtest.Variants())], atHour(hour).Add(1375*time.Millisecond), w)
			i++
			once, twice := painted(ctx), painted(ctx)
			expectEqual(t, w.Name(), twice, once)
		}
	}
}

// A frame paints every pixel: what the buffer held before shows nowhere.
func TestAFrameCoversTheBuffer(t *testing.T) {
	for _, in := range []layout.Insets{{}, {Top: 6, Right: 5, Bottom: 12, Left: 7}} {
		s, ok := layout.Compute(worldtest.Office().Pack, layout.Viewport{Size: layout.Size{W: 200, H: 140}, Insets: in}, nil, 0)
		if !ok {
			t.Fatalf("%+v must lay out", in)
		}
		ctx := emptyOffice(t, s, normal(), atHour(10), sky.Clear)
		a, b := pix.NewBuffer(s.BufW, s.BufH, black), pix.NewBuffer(s.BufW, s.BufH, white)
		Frame(ctx, a)
		Frame(ctx, b)
		expectEqual(t, "over white", b, a)
	}
}

// Every size of layout's TestComputeNeverPanics that lays out, on its floors and
// by day and by night in turn.
func TestPaintingEverySizeThatLaysOutDoesNotPanic(t *testing.T) {
	t.Parallel()
	testPack(t)
	type job struct {
		w, h, hour int
		seed       uint64
	}
	jobs := make(chan job)
	var wg sync.WaitGroup
	var count atomic.Int64
	for range runtime.GOMAXPROCS(0) {
		wg.Go(func() {
			for j := range jobs {
				s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(j.w, j.h), nil, j.seed)
				if !ok {
					continue
				}
				painted(emptyOffice(t, s, normal(), atHour(j.hour), sky.Fog))
				count.Add(1)
			}
		})
	}
	n := 0
	for w := 0; w <= 420; w += 7 {
		for h := 0; h <= 260; h += 5 {
			jobs <- job{w, h, []int{11, 23, 6}[n%3], uint64(n % 4)}
			n++
		}
	}
	close(jobs)
	wg.Wait()
	if count.Load() == 0 {
		t.Error("no size lays out")
	}
}

func TestWashSinceWashesExactlyTheDiffSetAndMatchesTheNaiveReference(t *testing.T) {
	washes := [][2]sky.Wash{
		{{Tint: pix.RGB{R: 255, G: 200, B: 150}, Strength: 0.35}, {Tint: pix.RGB{R: 10, G: 20, B: 40}, Strength: 0.15}},
		{{Tint: black, Strength: 1}, {Tint: white, Strength: 0.001}},
		{{Tint: pix.RGB{R: 90, G: 120, B: 200}, Strength: 0}, {Tint: pix.RGB{R: 200, G: 90, B: 30}, Strength: 0.6}},
	}
	sizes := [][2]int{{67, 9}, {192, 20}, {1, 3}, {0, 0}, {128, 16}, {128, 16}, {128, 16}}
	for i, wh := range sizes {
		wash, w, h := washes[i%len(washes)], wh[0], wh[1]
		next := noise(0x2545F491)
		buf := pix.NewBuffer(w, h, black)
		for y := range h {
			for x := range w {
				buf.Put(x, y, next())
			}
		}
		since := buf.Clone()
		if w > 0 && h > 0 {
			buf.Put(0, 0, next())
			buf.Put(w-1, h-1, next())
			for x := range min(w, 80) {
				buf.Put(x, h/2, next())
			}
			buf.Put(w/3, h-1, next())
			// A write of the identical value must stay invisible to the diff.
			buf.Put(w/2, 0, since.At(w/2, 0))
		}
		want := buf.Clone()
		for y := range h {
			for x := range w {
				if c := want.At(x, y); c != since.At(x, y) {
					want.Put(x, y, washObject(c, wash))
				}
			}
		}
		washSince(buf, since, wash)
		expectEqual(t, "washed", buf, want)
	}
}

// noise is a generator of noisy colors.
func noise(seed uint32) func() pix.RGB {
	return func() pix.RGB {
		seed = seed*1664525 + 1013904223
		return pix.RGB{R: uint8(seed >> 24), G: uint8(seed >> 16), B: uint8(seed >> 8)}
	}
}

// The neon halo lifts the window glass it falls on: the frame lit by the tube
// differs from the one with the tube off on glass the sign does not cover.
func TestTheNeonHaloLiftsTheWindowGlassItFallsOn(t *testing.T) {
	s := office(t, 192, 160)
	paint := func(levels light.NeonLevels) *pix.Buffer {
		return painted(litOffice(t, s, normal(), atHour(23), sky.Clear, &light.Inputs{IndoorScale: 1, Neon: levels}))
	}
	lit, dark := paint(neonFlash), paint(neonVacant)
	sign := s.BoardPanel()
	lifted := 0
	for _, pane := range s.WindowPanes() {
		for y := pane.Y; y < pane.Bottom(); y++ {
			for x := pane.X; x < pane.Right(); x++ {
				if !sign.Contains(layout.Point{X: x, Y: y}) && lit.At(x, y) != dark.At(x, y) {
					lifted++
				}
			}
		}
	}
	if lifted == 0 {
		t.Error("the sign's glow reaches no window glass")
	}
}

// The halo is laid last, in its own color: over the fixtures, so it lands on
// what hangs beside the sign, and after their wash, so the dark room does not dim
// it.
func TestTheNeonHaloIsLaidLastInItsOwnColour(t *testing.T) {
	// An office whose wall decor hangs within the halo's reach, at night, when the
	// wash is at its strongest.
	s := office(t, 120, 70)
	ctx := litOffice(t, s, normal(), atHour(23), sky.Clear, &light.Inputs{IndoorScale: 1, Neon: neonRunning})
	if ctx.Moment.Tones.ObjectWash[0].Strength <= 0 {
		t.Fatal("no wash at night: a halo laid under it would pass")
	}
	off := *ctx
	off.Lights.Neon.Strength = 0
	lit, dark := painted(ctx), painted(&off)

	want := dark.Clone()
	paintLight(want, &officeParts().Light, ctx.Lights.Neon, neonLookOf(neonRunning, ctx.Theme, officeParts().Sign.Neon).halo)
	expectEqual(t, "the halo over the halo-off frame", lit, want)

	// It changes pixels of a fixture the foreground painted, or one laid under the
	// fixtures would pass.
	onFixtures := 0
	for _, f := range s.Fixtures() {
		if f.Backdrop || !ctx.Lights.Neon.Bounds().Overlaps(f.Visual) {
			continue
		}
		alone := pix.NewBuffer(s.BufW, s.BufH, blank)
		paintFixture(ctx, alone, &f)
		for y := f.Visual.Y; y < f.Visual.Bottom(); y++ {
			for x := f.Visual.X; x < f.Visual.Right(); x++ {
				if alone.At(x, y) != blank && lit.At(x, y) != dark.At(x, y) {
					onFixtures++
				}
			}
		}
	}
	if onFixtures == 0 {
		t.Error("the halo reaches no fixture here")
	}
}

// A monitor's halo lies on the ground and all that is laid there, shadows last,
// under whatever stands and out of its wash, on a dark theme alone.
func TestAMonitorHaloLiesUnderWhatStands(t *testing.T) {
	s := office(t, 168, 116)
	for _, th := range worldtest.Variants() {
		plain := emptyOffice(t, s, th, atHour(23), sky.Clear)
		if plain.Moment.Tones.ObjectWash[0].Strength <= 0 {
			t.Fatal("no wash at night: a halo under it would pass")
		}
		// One over every stretch of the floor, furnished or bare.
		lit := *plain
		for y := s.WallBandH() + 2; y < s.BufH; y += 3 {
			for x := 2; x < s.BufW-3; x += 7 {
				lit.Lights.MonitorHalos = append(lit.Lights.MonitorHalos, halo(x, y))
			}
		}
		without, with := painted(plain), painted(&lit)
		if th.Kind != theme.Dark {
			expectEqual(t, th.Name+", a light theme", with, without)
			continue
		}
		over, stands := without.Clone(), standing(plain)
		for _, h := range lit.Lights.MonitorHalos {
			paintLight(over, &worldtest.Office().Parts.Light, h, h.Hue)
		}
		bare, hidden := 0, 0
		for i, c := range with.Pix() {
			switch {
			case !stands[i] && c != over.Pix()[i]:
				t.Fatalf("%s: pixel %d of the ground is %v, want %v", th.Name, i, c, over.Pix()[i])
			case over.Pix()[i] == without.Pix()[i]:
			case !stands[i]:
				bare++
			case c == without.Pix()[i]:
				hidden++
			}
		}
		if bare < 500 || hidden < 500 {
			t.Errorf("%s: halos show on %d pixels of the ground and stay under %d of what stands", th.Name, bare, hidden)
		}
	}
}

// standing is the pixels of ctx's frame that what stands in it paints.
func standing(ctx *Context) []bool {
	_, queue := queueFixtures(ctx.Scene.Fixtures())
	queue = append(queue, queueRoomWalls(ctx.Scene, ctx.Theme, officeGlass())...)
	sortDrawables(queue)
	on := make([]bool, ctx.Scene.BufW*ctx.Scene.BufH)
	// What is translucent, or of the ground's own color, differs from one of these.
	for _, ground := range []pix.RGB{black, white, blank} {
		buf := pix.NewBuffer(ctx.Scene.BufW, ctx.Scene.BufH, ground)
		for _, d := range queue {
			d.paint(ctx, buf)
		}
		for i, c := range buf.Pix() {
			on[i] = on[i] || c != ground
		}
	}
	return on
}

// The sign and the clock light themselves, so a dark room leaves their colors;
// the runner, painted in the same pass, dims with it.
func TestTheNightDimsTheRunnerAndSparesTheClock(t *testing.T) {
	s := office(t, 168, 116)
	ctx := emptyOffice(t, s, normal(), atHour(0), sky.Clear)
	buf := painted(ctx)
	var face, runner int
	for _, f := range s.Fixtures() {
		for y := f.Visual.Y; y < f.Visual.Bottom(); y++ {
			for x := f.Visual.X; x < f.Visual.Right(); x++ {
				switch c := buf.At(x, y); {
				case f.Kind == layout.FixtureClock && c == ctx.Theme.Office.ClockFace:
					face++
				case f.Kind == layout.FixtureRunner && c == ctx.Theme.Office.RunnerBase:
					runner++
				}
			}
		}
	}
	if face == 0 {
		t.Error("the clock's face is dimmed")
	}
	if runner != 0 {
		t.Errorf("%d runner pixels keep their daylight color at midnight", runner)
	}
}

// A frame's allocations are its fixtures' and its scratch buffers', never its
// pixels': at 7:00, where the sun spills and the lamps are lit, fewer than one
// for thirty of them.
func TestAFrameAllocatesNothingPerPixel(t *testing.T) {
	s := office(t, 226, 148)
	ctx := emptyOffice(t, s, normal(), atHour(7), sky.Clear)
	if len(ctx.Lights.Spills) == 0 {
		t.Fatal("no spill to check")
	}
	buf := pix.NewBuffer(s.BufW, s.BufH, black)
	if n := testing.AllocsPerRun(5, func() { Frame(ctx, buf) }); n > float64(len(buf.Pix())/30) {
		t.Errorf("%v allocations a frame of %d pixels", n, len(buf.Pix()))
	}
}

func BenchmarkFrame(b *testing.B) {
	for _, hour := range []int{12, 23} {
		b.Run(atHour(hour).Format("15:04"), func(b *testing.B) {
			s := office(b, 226, 148)
			ctx := emptyOffice(b, s, normal(), atHour(hour), sky.Overcast)
			buf := pix.NewBuffer(s.BufW, s.BufH, black)
			b.ReportAllocs()
			for b.Loop() {
				Frame(ctx, buf)
			}
		})
	}
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }
