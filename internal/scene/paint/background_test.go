package paint

import (
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// bareWall is a wall w wide with its band bandH tall, and no door.
func bareWall(w, bandH int) wall {
	span := layout.Span{Start: 0, End: w}
	return wall{
		room: officeRoom(), frame: officeParts().Window.Frame, span: span, bandH: bandH,
		bays: layout.WindowBays(officeRoom(), span, layout.Span{}),
	}
}

// paintBand paints the ground, the wall band bandH tall and every window a wall
// as wide as buf shows, at m.
func paintBand(buf *pix.Buffer, bandH int, m *sky.Moment, th *theme.Theme) {
	w := bareWall(buf.W(), bandH)
	paintGroundAndWalls(buf, w, &m.Tones, th, officeParts(), worldtest.Office().Pack)
	paintWindows(buf, w, nil, &m.Tones, th)
}

// spill is the sun's spill below a window at x, from row 0, leaning slant.
func spill(x int, slant float32) light.Emitter {
	fall := worldtest.Office().Parts.Light.Falloff
	return light.Emitter{
		Kind:     light.WindowSpill,
		Light:    light.Spill{X: x, W: officeRoom().WindowW, Slant: slant, Depth: fall.SpillDepth, Widen: fall.SpillMaxWiden},
		Strength: 0.32,
	}
}

func TestShortBufferClampsSpillAndWindowWithoutPanic(t *testing.T) {
	th := normal()
	const bandH, bufW = 18, 60
	// The height sits just above the band so the window glass and the spill
	// both straddle the bottom edge.
	const bufH = bandH + 2
	fill := pix.RGB{R: 5, G: 5, B: 5}
	buf := pix.NewBuffer(bufW, bufH, fill)
	timing := clock.Full.Timing(atMS(12 * clock.HourMS))
	parts := &worldtest.Office().Parts
	m := sky.Resolve(sky.At(timing, sky.Clear), th, &parts.View, &parts.Light, 0, timing)
	paintBand(buf, bandH, &m, th)
	e := spill(0, 0)
	fall := worldtest.Office().Parts.Light.Falloff
	e.Light = light.Spill{W: officeRoom().WindowW, Top: bandH, Depth: fall.SpillDepth, Widen: fall.SpillMaxWiden}
	paintLight(buf, &worldtest.Office().Parts.Light, e, th.Lighting.SunSpill)
	if buf.At(0, 0) == fill {
		t.Error("the wall band should still paint in the in-bounds rows")
	}
	if buf.At(1, bufH-1) == fill {
		t.Error("the spill should still paint its in-bounds rows")
	}
}

func TestTheWallBetweenTwoWindowsIsOneFramePost(t *testing.T) {
	th := normal()
	const bufW, bufH, bandH = 160, 96, 24
	buf := pix.NewBuffer(bufW, bufH, pix.RGB{R: 9, G: 9, B: 9})
	m := momentAt(th, atHour(12), sky.Clear)
	paintGroundAndWalls(buf, bareWall(bufW, bandH), &m.Tones, th, officeParts(), worldtest.Office().Pack)
	rows, posts := layout.WindowRows(officeRoom(), bandH), 0
	for _, post := range layout.WindowPosts(officeRoom(), layout.Span{Start: 0, End: bufW}) {
		posts++
		for x := post.Start; x < post.End; x++ {
			for y := rows.Start; y < rows.End; y++ {
				if buf.At(x, y) != th.Surface.WindowFrame {
					t.Fatalf("post %v at (%d, %d): %v", post, x, y, buf.At(x, y))
				}
			}
		}
	}
	if posts == 0 {
		t.Error("this wall has no posts")
	}
	if got := buf.At(0, layout.WallTrimRow(officeRoom(), bandH)); got != th.Surface.WallTrim {
		t.Errorf("the band's foot is %v, want its trim", got)
	}
}

func TestTheClassicLaysTheCarpetTheModelTints(t *testing.T) {
	th := normal()
	const bandH, bufW, bufH = 18, 60, 60
	m := momentAt(th, atHour(12), sky.Rain)
	buf := pix.NewBuffer(bufW, bufH, pix.RGB{R: 5, G: 5, B: 5})
	paintBand(buf, bandH, &m, th)
	tint, share := m.Tones.GroundTint, worldtest.Office().Parts.View.CitySky.GroundTintShare
	seen := map[pix.RGB]int{}
	for _, c := range []pix.RGB{th.Surface.CarpetLight, th.Surface.CarpetBase, th.Surface.CarpetDark} {
		seen[c.Mix(tint, share)] = 0
	}
	for y := bandH; y < bufH; y++ {
		for x := range bufW {
			c := buf.At(x, y)
			if _, ok := seen[c]; !ok {
				t.Fatalf("(%d,%d) is %v, none of the model's three tones", x, y, c)
			}
			seen[c]++
		}
	}
	// two of the speckle's 17 values each to the lit and the dark tone
	for c, n := range seen {
		if n == 0 {
			t.Errorf("no pixel takes %v", c)
		}
	}
	if base := seen[th.Surface.CarpetBase.Mix(tint, share)]; base*2 < bufW*(bufH-bandH) {
		t.Errorf("the base covers only %d pixels", base)
	}
}

// Until what is seen through the windows is drawn, the glass holds the sky's
// zenith color; the frame, mullion and transom are the theme's.
func TestWindowPanesHoldTheSkysZenithColour(t *testing.T) {
	s := office(t, 168, 116)
	th := normal()
	m := momentAt(th, atHour(12), sky.Clear)
	buf := pix.NewBuffer(s.BufW, s.BufH, black)
	w := wallOf(s, &officeParts().Window, worldtest.Office().Pack)
	paintGroundAndWalls(buf, w, &m.Tones, th, officeParts(), worldtest.Office().Pack)
	paintWindows(buf, w, nil, &m.Tones, th)
	rows := layout.WindowRows(officeRoom(), w.bandH)
	glass, frame := 0, 0
	for _, bay := range w.bays {
		size := layout.Size{W: bay.W, H: rows.Len()}
		for dy := range size.H {
			for dx := range size.W {
				want, n := m.Tones.GlassZenith, &glass
				if layout.WindowFrame(officeRoom(), officeParts().Window.Frame.TransomPct, dx, dy, size) {
					want, n = th.Surface.WindowFrame, &frame
				}
				if got := buf.At(bay.X+dx, rows.Start+dy); got != want {
					t.Fatalf("bay %d (%d,%d): %v, want %v", bay.Idx, dx, dy, got, want)
				}
				*n++
			}
		}
	}
	if glass == 0 || frame == 0 {
		t.Errorf("%d glass and %d frame pixels", glass, frame)
	}
}

func TestTheWindowsShowTheOutsideTheyAreGiven(t *testing.T) {
	s := office(t, 168, 116)
	th := normal()
	m := momentAt(th, atHour(12), sky.Clear)
	buf := pix.NewBuffer(s.BufW, s.BufH, black)
	w := wallOf(s, &officeParts().Window, worldtest.Office().Pack)
	red := pix.RGB{R: 255}
	views := outside.Plain(outside.WallOf(s), &officeParts().Window, red)
	paintGroundAndWalls(buf, w, &m.Tones, th, officeParts(), worldtest.Office().Pack)
	paintWindows(buf, w, views, &m.Tones, th)
	rows := layout.WindowRows(officeRoom(), w.bandH)
	glass, frame := 0, 0
	for _, bay := range w.bays {
		size := layout.Size{W: bay.W, H: rows.Len()}
		for dy := range size.H {
			for dx := range size.W {
				want, n := red, &glass
				if layout.WindowFrame(officeRoom(), officeParts().Window.Frame.TransomPct, dx, dy, size) {
					want, n = th.Surface.WindowFrame, &frame
				}
				if got := buf.At(bay.X+dx, rows.Start+dy); got != want {
					t.Fatalf("bay %d (%d,%d): %v, want %v", bay.Idx, dx, dy, got, want)
				}
				*n++
			}
		}
	}
	if glass == 0 || frame == 0 {
		t.Errorf("%d glass and %d frame pixels", glass, frame)
	}
}

func TestASpillLeaningOffTheLeftEdgeIsClipped(t *testing.T) {
	fill := pix.RGB{R: 20, G: 20, B: 24}
	const windowX = 1
	depth := worldtest.Office().Parts.Light.Falloff.SpillDepth
	bufW := windowX + officeRoom().WindowW + depth
	buf := pix.NewBuffer(bufW, depth, fill)
	// One column left per row: every row past the first leans off the edge.
	paintLight(buf, &worldtest.Office().Parts.Light, spill(windowX, -1), normal().Lighting.SunSpill)
	for dy := range depth {
		widen := min(dy/2, 3)
		span := layout.Span{Start: windowX - dy - widen, End: windowX - dy + officeRoom().WindowW + widen}
		for x := range bufW {
			lit := buf.At(x, dy) != fill
			// The sill row is at the spill's peak, so every cell of it lights; the
			// rows below dither out, but never past the clipped span.
			if lit && !span.Contains(x) || dy == 0 && lit != span.Contains(x) {
				t.Errorf("row %d column %d: lit %v", dy, x, lit)
			}
		}
	}
}

func TestBlendGroundBandTintsOnlyTheBandAndNoopsAtZero(t *testing.T) {
	base := pix.RGB{R: 100, G: 100, B: 100}
	buf := pix.NewBuffer(3, 4, base)
	blendGroundBand(buf, 1, 3, sky.Wash{Tint: black, Strength: 0})
	expectEqual(t, "no strength", buf, pix.NewBuffer(3, 4, base))
	blendGroundBand(buf, 1, 3, sky.Wash{Tint: black, Strength: 0.5})
	blended := pix.Blend(base, black, 0.5)
	for x := range 3 {
		for y, want := range []pix.RGB{base, blended, blended, base} {
			if got := buf.At(x, y); got != want {
				t.Errorf("(%d,%d) is %v, want %v", x, y, got, want)
			}
		}
	}
}

func TestBlendGroundBandMatchesThePerPixelBlendReference(t *testing.T) {
	next := noise(0x9E3779B9)
	for _, tint := range []pix.RGB{{R: 255, G: 244, B: 214}, {R: 24, G: 32, B: 64}, black} {
		for _, s := range []float32{0.001, 0.22, 0.45, 0.999, 1} {
			buf := pix.NewBuffer(67, 11, black)
			for y := range buf.H() {
				for x := range buf.W() {
					buf.Put(x, y, next())
				}
			}
			want := buf.Clone()
			for y := 2; y < 9; y++ {
				for x := range buf.W() {
					want.Put(x, y, pix.Blend(want.At(x, y), tint, s))
				}
			}
			blendGroundBand(buf, 2, 9, sky.Wash{Tint: tint, Strength: s})
			expectEqual(t, "blended", buf, want)
		}
	}
}

func TestBlendGroundBandClampsDegenerateBounds(t *testing.T) {
	wash := sky.Wash{Tint: pix.RGB{R: 200, G: 180, B: 120}, Strength: 0.5}
	buf := pix.NewBuffer(6, 5, pix.RGB{R: 40, G: 50, B: 60})
	before := buf.Clone()
	blendGroundBand(buf, 4, 2, wash)
	blendGroundBand(buf, 9, 12, wash)
	expectEqual(t, "an empty band, and one past the bottom edge", buf, before)
	blendGroundBand(buf, 3, 12, wash)
	want := before.Clone()
	for y := 3; y < 5; y++ {
		for x := range 6 {
			want.Put(x, y, pix.Blend(want.At(x, y), wash.Tint, wash.Strength))
		}
	}
	expectEqual(t, "clamped to the buffer's height", buf, want)
}

func TestAGroundWashLaysItsBlendsInOrder(t *testing.T) {
	paint := func(wash [2]sky.Wash) pix.RGB {
		buf := pix.NewBuffer(3, 4, pix.RGB{R: 100, G: 100, B: 100})
		paintGroundWash(buf, 1, 3, wash)
		return buf.At(0, 1)
	}
	dark, lit := sky.Wash{Tint: black, Strength: 0.5}, sky.Wash{Tint: white, Strength: 0.5}
	if got, want := paint([2]sky.Wash{dark, lit}), (pix.RGB{R: 153, G: 153, B: 153}); got != want {
		t.Errorf("dim then lift is %v, want %v", got, want)
	}
	if got, want := paint([2]sky.Wash{lit, dark}), (pix.RGB{R: 89, G: 89, B: 89}); got != want {
		t.Errorf("lift then dim is %v, want %v", got, want)
	}
}

const (
	// panelAt is room for the panel plus its whole halo on every side.
	panelAt = 12
	// litStrength is a lit sign's halo strength at the tube.
	litStrength = 0.5
)

var plainWall = pix.RGB{R: 90, G: 90, B: 90}

// glow is a neon halo around the panel, thrown at strength.
func glow(panel layout.Bounds, strength float32) light.Emitter {
	reach := worldtest.Office().Parts.Sign.Neon.HaloRadius
	return light.Emitter{
		Kind:     light.NeonGlow,
		Light:    light.Glow{At: layout.Point{X: panel.X, Y: panel.Y}, W: panel.W, H: panel.H, Reach: reach},
		Strength: strength,
	}
}

func litWall(levels light.NeonLevels) (*pix.Buffer, neonLook) {
	side := panelAt*2 + officeRoom().NeonPanelW
	buf := pix.NewBuffer(side, side, plainWall)
	look := neonLookOf(levels, normal(), officeParts().Sign.Neon)
	panel := layout.Bounds{X: panelAt, Y: panelAt, W: officeRoom().NeonPanelW, H: officeRoom().NeonPanelH}
	paintNeonPanel(buf, panel, officeRoom().NeonPanelBorder, look)
	paintLight(buf, &worldtest.Office().Parts.Light, glow(panel, litStrength), look.halo)
	return buf, look
}

// halo is a monitor's halo centered on (x, y), over an edit.
func halo(x, y int) light.Emitter {
	fall := worldtest.Office().Parts.Light.Falloff
	patch := light.Patch{Center: layout.Point{X: x, Y: y}, W: fall.MonitorHaloW, H: fall.MonitorHaloH, Share: fall.MonitorHaloShare}
	return light.Emitter{
		Kind: light.MonitorHalo, Light: patch, Strength: 0.8,
		Hue: worldtest.Variant("cyberpunk").ToolGlow.Edit,
	}
}

func TestCeilingHaloPaintedOnDarkTheme(t *testing.T) {
	buf := pix.NewBuffer(160, 90, black)
	first, second := halo(50, 10), halo(80, 40)
	second.Hue = pix.RGB{B: 200}
	paintMonitorHalos(buf, &worldtest.Office().Parts.Light, worldtest.Variant("cyberpunk"), []light.Emitter{first, second})
	if got, want := buf.At(50, 10), pix.Blend(black, first.Hue, 0.32); got != want {
		t.Errorf("the center of a halo is %v, want %v", got, want)
	}
	if got, want := buf.At(80, 40), pix.Blend(black, second.Hue, 0.32); got != want {
		t.Errorf("the center of another is %v, want %v", got, want)
	}
}

func TestCeilingHaloSkippedOnLightTheme(t *testing.T) {
	buf := pix.NewBuffer(160, 90, black)
	paintMonitorHalos(buf, &worldtest.Office().Parts.Light, normal(), []light.Emitter{halo(50, 10)})
	if _, ok := paintedBox(buf, black); ok {
		t.Error("a halo on a light theme")
	}
}

// Off-edge must clip, not panic.
func TestCeilingHaloNearEdgeDoesNotPanic(t *testing.T) {
	buf := pix.NewBuffer(6, 4, black)
	paintMonitorHalos(buf, &worldtest.Office().Parts.Light, worldtest.Variant("cyberpunk"), []light.Emitter{halo(5, 0)})
	if buf.At(5, 0) == black {
		t.Error("the in-bounds part of a halo paints nothing")
	}
}

func TestNeonHueIsTheBrandUntilSomeoneWaits(t *testing.T) {
	th := normal()
	for _, c := range []struct {
		levels light.NeonLevels
		want   pix.RGB
	}{{neonRunning, th.UI.NeonBrand}, {neonCalm, th.UI.NeonBrand}, {neonAlert, th.UI.NeonAlert}} {
		if got := neonLookOf(c.levels, th, officeParts().Sign.Neon).halo; got != c.want {
			t.Errorf("%+v: %v, want %v", c.levels, got, c.want)
		}
	}
}

// A full tube is its hue pushed its whiten toward the sign's white and an
// unpowered one is its black; the interior picks up its tint of the hue.
func TestAStarvedTubeIsDarkerThanALitOne(t *testing.T) {
	th, n := normal(), officeParts().Sign.Neon
	starved, running := neonLookOf(neonVacant, th, n), neonLookOf(neonRunning, th, n)
	if want := pix.Blend(th.UI.NeonBrand, n.White, n.TubeWhiten); running.tube != want {
		t.Errorf("a full tube is %v, want %v", running.tube, want)
	}
	if want := pix.Blend(n.Black, running.tube, neonVacant.Power); starved.tube != want {
		t.Errorf("a starved tube is %v, want %v", starved.tube, want)
	}
	if want := pix.Blend(th.Office.NeonPanelBg, th.UI.NeonBrand, n.InteriorTint); running.interior != want {
		t.Errorf("the interior is %v, want %v", running.interior, want)
	}
}

// A text cell shows only its bottom pixel under the board's text, so the
// interior must be one flat color and the halo must stay out of it.
func TestTheInteriorIsOneFlatColorTheHaloNeverEnters(t *testing.T) {
	buf, look := litWall(neonAlert)
	b := officeRoom().NeonPanelBorder
	for dy := range officeRoom().NeonPanelH {
		for dx := range officeRoom().NeonPanelW {
			want := look.interior
			if dx < b || dx >= officeRoom().NeonPanelW-b || dy < b || dy >= officeRoom().NeonPanelH-b {
				want = look.tube
			}
			if got := buf.At(panelAt+dx, panelAt+dy); got != want {
				t.Fatalf("(%d,%d) is %v, want %v", dx, dy, got, want)
			}
		}
	}
}

func TestTheHaloLightsTheWallBesideTheTubeAndStopsAtItsRadius(t *testing.T) {
	buf, _ := litWall(neonAlert)
	midY := panelAt + officeRoom().NeonPanelH/2
	if buf.At(panelAt-1, midY) == plainWall {
		t.Error("the wall next to the tube is unlit")
	}
	if buf.At(panelAt-officeParts().Sign.Neon.HaloRadius, midY) != plainWall {
		t.Error("the halo reaches its radius")
	}
	// A 4x4 tile's worth of the reach, beside the tube and near its edge: the
	// dither lights fewer of the far cells.
	litIn := func(x0 int) int {
		n := 0
		for dx := range 4 {
			for dy := range 4 {
				if buf.At(x0-dx, midY-2+dy) != plainWall {
					n++
				}
			}
		}
		return n
	}
	if near, far := litIn(panelAt-1), litIn(panelAt-3); near <= far {
		t.Errorf("%d cells lit near the tube, %d further out", near, far)
	}
}

// A falloff is a few flat tones, dithered, never a soft blend with a tone per
// pixel.
func TestAHaloPaintsNoMoreTonesThanItsRampHas(t *testing.T) {
	buf, look := litWall(neonAlert)
	tones := map[pix.RGB]bool{}
	for _, c := range buf.Pix() {
		if c != plainWall && c != look.tube && c != look.interior {
			tones[c] = true
		}
	}
	// A literal, not FalloffTones: the rule is "a few", whatever the constant
	// grows to.
	if len(tones) < 1 || len(tones) > 4 {
		t.Errorf("%d tones: %v", len(tones), tones)
	}
}

func TestAnUnpoweredHaloLeavesTheWallAlone(t *testing.T) {
	buf := pix.NewBuffer(60, 40, plainWall)
	panel := layout.Bounds{X: panelAt, Y: panelAt, W: officeRoom().NeonPanelW, H: officeRoom().NeonPanelH}
	paintLight(buf, &officeParts().Light, glow(panel, 0), neonLookOf(neonVacant, normal(), officeParts().Sign.Neon).halo)
	if _, ok := paintedBox(buf, plainWall); ok {
		t.Error("a halo of no strength paints")
	}
}

// Off-edge must clip, not panic.
func TestNeonPanelOffEdgeDoesNotPanic(t *testing.T) {
	buf := pix.NewBuffer(10, 10, black)
	look := neonLookOf(neonAlert, normal(), officeParts().Sign.Neon)
	panel := layout.Bounds{X: 8, Y: 8, W: 6, H: 5}
	paintNeonPanel(buf, panel, officeRoom().NeonPanelBorder, look)
	paintLight(buf, &worldtest.Office().Parts.Light, glow(panel, litStrength), look.halo)
	if buf.At(8, 8) == black {
		t.Error("the in-bounds frame paints nothing")
	}
}

// A shadow darkens the floor under its solid at strength, and paints nothing at
// none; past the buffer's edge it is clipped.
func TestAShadowPaintsOnlyAtStrength(t *testing.T) {
	shadow, fill := normal().Office.Shadow, pix.RGB{R: 30, G: 30, B: 30}
	depths := light.ContactShadows(&worldtest.Office().Parts.Light, []layout.Bounds{{X: 5, Y: 10, W: 10, H: 1}, {X: 15, Y: 18, W: 10, H: 1}})
	buf := pix.NewBuffer(20, 20, fill)
	paintShadows(buf, &worldtest.Office().Parts.Light, depths, 0, shadow)
	if _, ok := paintedBox(buf, fill); ok {
		t.Error("a shadow of no strength paints")
	}
	paintShadows(buf, &worldtest.Office().Parts.Light, depths, 0.9, shadow)
	if buf.At(10, 10) == fill {
		t.Error("no shadow under the solid's middle")
	}
}

// A painter that lights a cell outside an emitter's bounds breaks every cache
// that repaints only what those bounds say changed.
func TestEveryLightPaintsOnlyInsideItsBounds(t *testing.T) {
	s, pack := office(t, 192, 80), testPack(t)
	// 07:00 lights the lamps AND leans the sun through the windows.
	m := momentAt(normal(), atHour(7), sky.Clear)
	parts := &worldtest.Office().Parts
	l := light.Of(s, &m, pack, &light.Inputs{
		IndoorScale: 1, Neon: neonFlash, Light: &parts.Light, Sign: &parts.Sign, Signals: &worldtest.Office().Signals,
	})
	if len(l.Spills) == 0 || len(l.FloorLamps) != 1 {
		t.Fatal("no spill or no floor lamp to check")
	}
	emitters := append(append([]light.Emitter{}, l.FloorLamps...), l.Neon)
	emitters = append(emitters, l.Spills...)
	for _, d := range l.Desks {
		emitters = append(emitters, d.Lamp)
	}
	for _, e := range emitters {
		e.Strength = 1
		buf := pix.NewBuffer(s.BufW, s.BufH, plainWall)
		paintLight(buf, &worldtest.Office().Parts.Light, e, white)
		got, ok := paintedBox(buf, plainWall)
		b := e.Bounds()
		if !ok {
			t.Errorf("%+v lit nothing", e)
		} else if got.X < b.X || got.Y < b.Y || got.Right() > b.Right() || got.Bottom() > b.Bottom() {
			t.Errorf("%+v lit %+v, outside %+v", e, got, b)
		}
	}
}

func TestCorridorRunnerWeavesSparseDiamondsWithoutInnerEdgeRows(t *testing.T) {
	// Taste pin: stride-10 lattice, border rows only.
	o := normal().Office
	buf := pix.NewBuffer(60, 24, carpetTan)
	paintRunner(buf, layout.Bounds{X: 0, Y: 4, W: 60, H: 12}, normal(), officeParts().Furniture.Recolour)
	for _, c := range []struct {
		x, y int
		want pix.RGB
		what string
	}{
		{0, 4, o.RunnerEdge, "the top border row"},
		{30, 15, o.RunnerEdge, "the bottom border row"},
		{2, 5, o.RunnerBase, "the inner-edge row (dx=2, dy=1)"},
		{2, 8, o.RunnerBase, "an old stride-6 lattice point"},
		{7, 7, o.RunnerStripe, "(dx+dy)=10, on the lattice"},
		{11, 5, o.RunnerStripe, "(dx-dy)=10, on the lattice"},
		{0, 14, o.RunnerStripe, "(dx-dy)=-10, on the lattice"},
	} {
		if got := buf.At(c.x, c.y); got != c.want {
			t.Errorf("%s is %v, want %v", c.what, got, c.want)
		}
	}
	if buf.At(0, 3) != carpetTan || buf.At(0, 16) != carpetTan {
		t.Error("the runner paints past its box")
	}
}

// The dial is the size the layout hangs, and its hands quantize to eight
// directions: the minute hand two long up, down and across but one long on a
// diagonal, where the face is a pixel deep.
func TestTheClockTellsTheTime(t *testing.T) {
	s, th, dial := office(t, 168, 116), normal(), officeParts().Clock.Dial.Rows
	found := false
	for _, f := range s.Fixtures() {
		if f.Kind == layout.FixtureClock {
			found = true
			if f.Visual.W != len(dial[0]) || f.Visual.H != len(dial) {
				t.Errorf("the layout hangs a %dx%d clock, the dial is %dx%d", f.Visual.W, f.Visual.H, len(dial[0]), len(dial))
			}
		}
	}
	if !found {
		t.Fatal("no clock hangs at 168x116")
	}
	for _, c := range []struct {
		h, m int
		want []string // the dial: rim R, face F, hand H
	}{
		{3, 0, []string{"..RRR..", ".RFHFR.", "RFFHFFR", "RFFHHFR", "RFFFFFR", ".RFFFR.", "..RRR.."}},
		{18, 30, []string{"..RRR..", ".RFFFR.", "RFFFFFR", "RFFHFFR", "RFFHFFR", ".RFHFR.", "..RRR.."}},
		{9, 8, []string{"..RRR..", ".RFFFR.", "RFFFHFR", "RFHHFFR", "RFFFFFR", ".RFFFR.", "..RRR.."}},
		{12, 45, []string{"..RRR..", ".RFFFR.", "RFFFHFR", "RHHHFFR", "RFFFFFR", ".RFFFR.", "..RRR.."}},
	} {
		buf := pix.NewBuffer(9, 9, blank)
		now := time.Date(2026, 1, 2, c.h, c.m, 0, 0, time.FixedZone("z", 3*3600))
		paintClock(buf, layout.Point{X: 1, Y: 1}, now, th, officeParts().Clock.Dial)
		for y, row := range c.want {
			for x, ch := range row {
				want := map[rune]pix.RGB{'.': blank, 'R': th.Office.ClockRim, 'F': th.Office.ClockFace, 'H': th.Office.ClockHand}[ch]
				if got := buf.At(1+x, 1+y); got != want {
					t.Errorf("%02d:%02d (%d,%d) is %v, want %c", c.h, c.m, x, y, got, ch)
				}
			}
		}
	}
}
