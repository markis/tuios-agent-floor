package paint

import (
	"fmt"
	"reflect"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/agent"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/figure"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// alone is a context for painting one fixture on a blank buffer: no office
// around it, no light but lights.
func alone(tb testing.TB, th *theme.Theme, ms int64, lights *light.Lights) *Context {
	tb.Helper()
	timing := clock.Full.Timing(atMS(ms))
	pack := testPack(tb)
	return &Context{
		Scene: (&layout.Scene{}).WithPack(pack), Pack: pack, Theme: th, Parts: officeParts(), Signals: officeSignals(),
		Lights: *lights, Timing: timing,
	}
}

// The classic queues every fixture the roster yields, at the roster's depth and
// in roster order: one it drops or reorders fails here.
func TestTheClassicQueuesEveryFixtureTheRosterYields(t *testing.T) {
	for _, s := range offices(t) {
		fixtures := s.Fixtures()
		backdrop, sorted := queueFixtures(fixtures)
		var want []layout.Fixture
		for _, f := range fixtures {
			if f.Backdrop {
				want = append(want, f)
			}
		}
		if !slices.Equal(backdrop, want) {
			t.Fatalf("%dx%d: backdrop %v, want %v", s.BufW, s.BufH, backdrop, want)
		}
		i := 0
		for _, f := range fixtures {
			if f.Backdrop {
				continue
			}
			over := f.Tie == layout.FixtureOver
			if d := sorted[i]; d.row != f.SortRow || (d.layer == overFigures) != over {
				t.Fatalf("%dx%d: fixture %d at row %d layer %d, want row %d over %v", s.BufW, s.BufH, i, d.row, d.layer, f.SortRow, over)
			}
			i++
		}
		if i != len(sorted) {
			t.Fatalf("%dx%d: %d drawables for %d fixtures", s.BufW, s.BufH, len(sorted), i)
		}
	}
}

// Every fixture paints something inside the buffer: a kind the painter drops
// fails here.
func TestEveryFixturePaints(t *testing.T) {
	met := map[layout.FixtureKind]bool{}
	for _, s := range offices(t) {
		ctx := emptyOffice(t, s, normal(), atHour(0), sky.Clear)
		for _, f := range s.Fixtures() {
			if met[f.Kind] {
				continue
			}
			met[f.Kind] = true
			buf := pix.NewBuffer(s.BufW, s.BufH, blank)
			paintFixture(ctx, buf, &f)
			if _, ok := paintedBox(buf, blank); !ok {
				t.Errorf("fixture kind %d paints nothing", f.Kind)
			}
		}
	}
	for k := layout.FixtureDesk; k <= layout.FixtureClock; k++ {
		if !met[k] {
			t.Errorf("no office places fixture kind %d", k)
		}
	}
}

// Every fixture but a desk, whose lamp lights what is round it, and a counter,
// whose steam rises over it, paints inside its own box.
func TestAFixturePaintsInsideItsBox(t *testing.T) {
	for _, s := range offices(t) {
		ctx := emptyOffice(t, s, normal(), atHour(12), sky.Clear)
		for _, f := range s.Fixtures() {
			if f.Kind == layout.FixtureDesk || f.Kind == layout.FixtureStation && f.Station == layout.StationPantryCounter {
				continue
			}
			buf := pix.NewBuffer(s.BufW, s.BufH, blank)
			paintFixture(ctx, buf, &f)
			got, ok := paintedBox(buf, blank)
			v := f.Visual
			if !ok || got.X < v.X || got.Y < v.Y || got.Right() > v.Right() || got.Bottom() > v.Bottom() {
				t.Fatalf("%dx%d: kind %d painted %+v, its box is %+v", s.BufW, s.BufH, f.Kind, got, v)
			}
		}
		if s.BufW > 200 {
			break
		}
	}
}

// layout.Differences judges which fixtures the painter can draw over one
// another by layout.PaintBox. This holds the painter to it: on floors 0 to 4 at
// two panes, today's office and the one Build makes of it lifted, at night with
// an agent at every desk behind a full paper tower, a sheet starting to fall and
// a fresh cup, every stop busy and the door half open, painted at the beats a
// puff stands on each row of its rise, every fixture paints only inside its
// PaintBox. Where a PaintBox
// reaches past the art's box, some fixture of its kind (a desk by the way it
// faces, or an entry that steams) paints out to each edge it reaches to, so the
// box is no larger than the paint.
func TestAFixturePaintsOnlyInsideItsPaintBox(t *testing.T) {
	reached := map[string]*paintReach{}
	for _, wh := range [][2]int{{226, 150}, {100, 80}} {
		for floor := range 5 {
			s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(wh[0], wh[1]), nil, layout.FloorSeed(floor))
			if !ok {
				t.Fatalf("%dx%d floor %d must lay out", wh[0], wh[1], floor)
			}
			built, err := layout.Build(layout.Lift(s))
			if err != nil {
				t.Fatalf("%dx%d floor %d lifted does not build: %v", wh[0], wh[1], floor, err)
			}
			name := fmt.Sprintf("%dx%d floor %d", wh[0], wh[1], floor)
			paintsInsideItsPaintBox(t, name, s, reached)
			paintsInsideItsPaintBox(t, name+" built", built, reached)
		}
	}
	for _, kind := range []string{"desk facing north", "desk facing south", "steam"} {
		r := reached[kind]
		if r == nil {
			t.Errorf("no %s met", kind)
			continue
		}
		for i, edge := range []string{"top", "left", "right", "bottom"} {
			if r.past[i] && !r.met[i] {
				t.Errorf("a %s's PaintBox reaches past its art's box at the %s, and nothing paints out to it", kind, edge)
			}
		}
	}
}

// paintReach is, for a kind of fixture whose PaintBox reaches past its art's
// box, at which edges (top, left, right, bottom) it does, and at which some
// fixture of the kind paints out to it.
type paintReach struct{ past, met [4]bool }

// note records that a fixture whose PaintBox is box and art's box v painted got.
func (r *paintReach) note(box, v, got layout.Bounds) {
	past := [4]bool{box.Y < v.Y, box.X < v.X, box.Right() > v.Right(), box.Bottom() > v.Bottom()}
	met := [4]bool{got.Y == box.Y, got.X == box.X, got.Right() == box.Right(), got.Bottom() == box.Bottom()}
	for e := range past {
		r.past[e] = r.past[e] || past[e]
		r.met[e] = r.met[e] || past[e] && met[e]
	}
}

// reachKind is the kind a fixture whose PaintBox reaches past its art's box is
// counted as: a desk by the way it faces, else one that steams.
func reachKind(f *layout.Fixture) string {
	switch {
	case f.Kind != layout.FixtureDesk:
		return "steam"
	case f.Facing == art.North:
		return "desk facing north"
	}
	return "desk facing south"
}

// paintsInsideItsPaintBox fails t where a fixture of s paints outside its
// PaintBox at any of the beats, and notes in reached how far each kind of
// fixture whose box reaches past its art's paints.
func paintsInsideItsPaintBox(t *testing.T, name string, s *layout.Scene, reached map[string]*paintReach) {
	t.Helper()
	ctxs := nightAtWork(t, s)
	buf := pix.NewBuffer(s.BufW, s.BufH, blank)
	fixtures := s.Fixtures()
	for i := range fixtures {
		f := &fixtures[i]
		for p := range buf.Pix() {
			buf.Pix()[p] = blank
		}
		for _, ctx := range ctxs {
			paintFixture(ctx, buf, f)
		}
		got, ok := paintedBox(buf, blank)
		box := layout.PaintBox(worldtest.Office().Pack, f)
		if !ok {
			continue
		}
		if got.X < box.X || got.Y < box.Y || got.Right() > box.Right() || got.Bottom() > box.Bottom() {
			t.Errorf("%s: fixture %d %s (kind %d) paints %v, outside its PaintBox %v", name, i, f.Furniture, f.Kind, got, box)
		}
		if box == f.Visual {
			continue
		}
		r := reached[reachKind(f)]
		if r == nil {
			r = &paintReach{}
			reached[reachKind(f)] = r
		}
		r.note(box, f.Visual, got)
	}
}

// nightAtWork is s at each of steamBeats: an agent at every desk behind a full
// paper tower, a sheet starting to fall and a fresh cup, every stop busy and the
// door half open.
func nightAtWork(t *testing.T, s *layout.Scene) []*Context {
	t.Helper()
	beats := steamBeats()
	ctxs := make([]*Context, 0, len(beats))
	for _, now := range beats {
		slots := make([]*agent.Slot, 0, len(s.HomeDesks))
		for i := range s.HomeDesks {
			sl := sitter(fmt.Sprintf("desk-%d", i), i, editing(), now.Add(-time.Minute))
			sl.TokensUsed = tierTokens[len(tierTokens)-1]
			sl.LastUsage = &agent.UsageObservation{Delta: 1 << 20, SeenAt: now}
			slots = append(slots, sl)
		}
		ctx := withCup(withAgents(emptyOffice(t, s, normal(), now, sky.Clear), slots...), 10*time.Second)
		ctx.Busy = make([]bool, len(s.Waypoints)+8)
		for i := range ctx.Busy {
			ctx.Busy[i] = true
		}
		ctx.Door = 1
		ctxs = append(ctxs, ctx)
	}
	return ctxs
}

// steamBeats is instants from hour 3 on, a Full tick apart, whose beats stand a
// whole number of rows into a puff's cycle, one for each such number: between
// them the puffs stand on every row they rise through.
func steamBeats() []time.Time {
	var out []time.Time
	for at := atHour(3); len(out) <= SteamCycleMS/SteamRowMS; at = at.Add(clock.FullTick) {
		if clock.Full.Beat(at).MS()%SteamCycleMS%SteamRowMS == 0 {
			out = append(out, at)
		}
	}
	return out
}

// The self-lit wall fixtures are the only ones spared the hour's wash.
func TestOnlyTheNeonSignAndTheClockAreSparedTheWash(t *testing.T) {
	for k := layout.FixtureDesk; k <= layout.FixtureClock; k++ {
		if want := k == layout.FixtureNeonSign || k == layout.FixtureClock; sparedTheWash(k, officeParts()) != want {
			t.Errorf("kind %d spared: %v", k, !want)
		}
	}
}

// Only the background pass can spare a fixture the hour's wash, and it paints
// every spared one before every washed one, so the roster must list them that
// way or the pass paints out of its order.
func TestTheRosterListsSparedBackdropBeforeWashed(t *testing.T) {
	spared := 0
	for _, s := range offices(t) {
		washed := false
		for _, f := range s.Fixtures() {
			if !sparedTheWash(f.Kind, officeParts()) {
				washed = washed || f.Backdrop
				continue
			}
			spared++
			if !f.Backdrop {
				t.Errorf("kind %d is spared, and no backdrop", f.Kind)
			}
			if washed {
				t.Errorf("%dx%d: kind %d comes after a washed backdrop", s.BufW, s.BufH, f.Kind)
			}
		}
	}
	if spared == 0 {
		t.Error("the sweep spares no fixture")
	}
}

func deskAt(p layout.Point, f art.Facing) *layout.Fixture {
	return &layout.Fixture{
		Kind: layout.FixtureDesk, At: p, Pivot: layout.PivotTopLeft, Facing: f, Piece: art.Desk, HasPiece: true,
		Visual: layout.Bounds{X: p.X, Y: p.Y, W: 14, H: 8},
	}
}

// deskLights is the lights of a desk at p facing f at full dark, its lamp and
// screen at indoor.
func deskLights(tb testing.TB, p layout.Point, f art.Facing, indoor float32) *light.Lights {
	tb.Helper()
	bulb, lit := testPack(tb).BulbOffset(f), &worldtest.Office().Parts.Light
	lamp := light.Emitter{Kind: light.DeskLamp, Light: light.Halo{
		Center: layout.Point{X: p.X + bulb.X, Y: p.Y + bulb.Y}, Radius: lit.Falloff.DeskLampRadius, Share: lit.Falloff.DeskLampMax,
	}, Strength: indoor}
	return &light.Lights{Desks: []light.DeskLights{{Lamp: lamp, ScreenIdle: light.ScreenIdle(lit, f, 1, indoor)}}}
}

// An unlit desk is its art standing a bezel above its row, its front over it
// where it faces the viewer, with no props.
func TestAnUnlitEmptyDeskIsItsArtAlone(t *testing.T) {
	pack, p := testPack(t), layout.Point{X: 40, Y: 30}
	for _, f := range []art.Facing{art.North, art.South, art.East, art.West} {
		buf, want := pix.NewBuffer(120, 80, blank), pix.NewBuffer(120, 80, blank)
		paintFixture(alone(t, normal(), 0, deskLights(t, p, f, 0)), buf, deskAt(p, f))
		if f == art.North {
			art.Blit(pack.Piece(art.DeskNorth).FrameAt(0), 40, 27, want)
		} else {
			art.Blit(pack.Piece(art.Desk).FrameAt(0), 40, 29, want)
			art.Blit(pack.Piece(art.DeskFront).FrameAt(0), 40, 29, want)
		}
		expectEqual(t, "desk", buf, want)
	}
}

// The desk's lamp lights its front as it lights the desk: at night a monitor
// cell under the pool keeps its lit color with the front drawn over it.
func TestTheLampPoolLightsTheDeskFront(t *testing.T) {
	pack, p := testPack(t), layout.Point{X: 40, Y: 30}
	lights := deskLights(t, p, art.South, 1)
	buf := pix.NewBuffer(120, 80, blank)
	paintFixture(alone(t, normal(), 0, lights), buf, deskAt(p, art.South))
	desk, front := pack.Piece(art.Desk).FrameAt(0), pack.Piece(art.DeskFront).FrameAt(0)
	const top = 29
	want := pix.NewBuffer(120, 80, blank)
	art.Blit(desk, p.X, top, want)
	paintLight(want, &worldtest.Office().Parts.Light, lights.Desks[0].Lamp, normal().Lighting.DeskLamp)
	pooled := 0
	for y := range front.H() {
		for x := range front.W() {
			if px, _ := front.Get(x, y); !px.Opaque {
				continue
			}
			got, w := buf.At(p.X+x, top+y), want.At(p.X+x, top+y)
			if got != w {
				t.Errorf("the front at (%d, %d) lost its light: %v, want %v", x, y, got, w)
			}
			if px, _ := desk.Get(x, y); px.C != w {
				pooled++
			}
		}
	}
	if pooled == 0 {
		t.Error("the pool must reach the front")
	}
}

// The standby glow lands on the back-turned desk's glass and nowhere else.
func TestTheGlowLandsOnTheDeskArtsMonitor(t *testing.T) {
	pack := testPack(t)
	desk := pack.Piece(art.DeskNorth).FrameAt(0)
	glass := make([]pix.RGB, 0, 2)
	for _, key := range []rune{'j', 'J'} {
		px, ok := pack.Palette().Get(key)
		if !ok || !px.Opaque {
			t.Fatalf("no opaque screen key %q", key)
		}
		glass = append(glass, px.C)
	}
	buf := pix.NewBuffer(14, 11, blank)
	art.Blit(desk, 0, 0, buf)
	paintScreenIdle(buf, officeRoom(), layout.Point{}, normal().Effects.MonitorIdle, 0.5)
	lit := 0
	for y := range desk.H() {
		for x := range desk.W() {
			px, _ := desk.Get(x, y)
			if !px.Opaque || buf.At(x, y) == px.C {
				continue
			}
			lit++
			if !slices.Contains(glass, px.C) {
				t.Errorf("(%d,%d) glows and is no glass", x, y)
			}
			if want := pix.Blend(px.C, normal().Effects.MonitorIdle, 0.5); buf.At(x, y) != want {
				t.Errorf("(%d,%d) is %v, want %v", x, y, buf.At(x, y), want)
			}
		}
	}
	if lit != 12 {
		t.Errorf("%d cells glow, the glass is 6 by 2", lit)
	}
}

// The office chair draws inside its own box, clear of both flank columns, so a
// seated occupant's shoulders stay visible.
func TestPaintChairBackWritesItsMaskAndNothingOutsideIt(t *testing.T) {
	buf := pix.NewBuffer(64, 32, blank)
	box := layout.Bounds{X: 20, Y: 10, W: 8, H: 5}
	paintFixture(alone(t, normal(), 0, &light.Lights{}), buf, &layout.Fixture{
		Kind: layout.FixtureDeskChair, At: layout.Point{X: 20, Y: 10}, Pivot: layout.PivotTopLeft, Visual: box,
		Piece: art.DeskChair, HasPiece: true, Furniture: layout.CatalogName(layout.DeskChair),
	})
	got, ok := paintedBox(buf, blank)
	if !ok || got.Y != box.Y || got.Bottom() > box.Bottom() || got.X <= box.X || got.Right() >= box.Right() {
		t.Errorf("the chair painted %+v of %+v", got, box)
	}
}

// Seats we see the back of, and the lounge couch, are the sofa's art top to
// bottom: each as an office lays it, moved to one spot.
func TestMeetingSofaMirroredFlipsVertically(t *testing.T) {
	at := layout.Point{X: 30, Y: 30}
	laid := map[layout.FixtureKind]map[bool]layout.Fixture{}
	for _, s := range offices(t) {
		for _, f := range s.Fixtures() {
			if f.Kind != layout.FixtureMeetingSofa && f.Kind != layout.FixtureLoungeCouch {
				continue
			}
			if laid[f.Kind] == nil {
				laid[f.Kind] = map[bool]layout.Fixture{}
			}
			laid[f.Kind][f.FacesAway] = f
		}
	}
	paint := func(kind layout.FixtureKind, away bool) *pix.Buffer {
		f, ok := laid[kind][away]
		if !ok {
			t.Fatalf("no office lays kind %d facing away %v", kind, away)
		}
		f.At = at
		buf := pix.NewBuffer(80, 80, blank)
		paintFixture(alone(t, normal(), 0, &light.Lights{}), buf, &f)
		return buf
	}
	plain, flipped := paint(layout.FixtureMeetingSofa, false), paint(layout.FixtureMeetingSofa, true)
	box, ok := paintedBox(plain, blank)
	if !ok {
		t.Fatal("no sofa")
	}
	differs := false
	for y := range box.H {
		for x := box.X; x < box.Right(); x++ {
			up, down := plain.At(x, box.Y+y), flipped.At(x, box.Bottom()-1-y)
			if up != down {
				t.Fatalf("row %d column %d: %v, its mirror %v", y, x, up, down)
			}
			differs = differs || plain.At(x, box.Y+y) != flipped.At(x, box.Y+y)
		}
	}
	if !differs {
		t.Error("the sofa's art is the same both ways up")
	}
	expectEqual(t, "the lounge couch", paint(layout.FixtureLoungeCouch, false), flipped)
}

// A chair's backrest is on the side away from the table it faces.
func TestAMeetingChairBacksAwayFromItsFacing(t *testing.T) {
	at := layout.Point{X: 30, Y: 20}
	for _, c := range []struct {
		facing art.Facing
		dx     int
	}{{art.East, -3}, {art.West, 3}} {
		buf := pix.NewBuffer(60, 40, blank)
		paintFixture(alone(t, normal(), 0, &light.Lights{}), buf, &layout.Fixture{
			Kind: layout.FixtureMeetingChair, At: at, Visual: chairBoxAt(at), Facing: c.facing, Furniture: layout.CatalogName(layout.MeetingChair),
		})
		if buf.At(at.X+c.dx, at.Y) != normal().Furniture.ChairTrim || buf.At(at.X-c.dx, at.Y) != blank {
			t.Errorf("facing %d: its back is not %d columns off its middle", c.facing, c.dx)
		}
	}
}

func applianceAt(tb testing.TB, station layout.Station, p art.Piece, th *theme.Theme, ms int64) *pix.Buffer {
	tb.Helper()
	buf := pix.NewBuffer(80, 80, blank)
	kind := map[layout.Station]layout.FurnitureKind{
		layout.StationVendingMachine: layout.VendingMachine, layout.StationPrinter: layout.Printer,
	}[station]
	paintFixture(alone(tb, th, ms, &light.Lights{}), buf, &layout.Fixture{
		Kind: layout.FixtureStation, Station: station, At: layout.Point{X: 30, Y: 30}, Piece: p, HasPiece: true,
		Furniture: layout.CatalogName(kind),
	})
	return buf
}

// In every theme, each appliance role lands on the cells the 1x vending art
// draws in it.
func TestAVendingMachineTakesItsThemesColours(t *testing.T) {
	vis := layout.Def(worldtest.Office().Pack, layout.VendingMachine).Visual
	vx, vy := 30-vis.W/2, 30-vis.H/2
	for _, th := range worldtest.Variants() {
		a := th.Appliance
		buf := applianceAt(t, layout.StationVendingMachine, art.VendingMachine, th, 0)
		for _, c := range []struct {
			dx, dy int
			want   pix.RGB
			role   string
		}{
			{0, 1, a.VendingPanel, "the panel, under its lit top row"},
			{1, 2, a.VendingDrinks[0], "the first drink"},
			{4, 2, a.VendingDrinks[3], "the fourth drink"},
			{5, 5, a.VendingTrim, "the coin plate"},
			{1, 10, a.VendingDark, "the pickup tray"},
			{0, 2, a.VendingBody, "the body"},
		} {
			if got := buf.At(vx+c.dx, vy+c.dy); got != c.want {
				t.Errorf("%s: %s is %v, want %v", th.Name, c.role, got, c.want)
			}
		}
	}
}

func TestAPrinterTakesItsThemesColours(t *testing.T) {
	vis := layout.Def(worldtest.Office().Pack, layout.Printer).Visual
	px, py := 30-vis.W/2, 30-vis.H/2
	for _, th := range worldtest.Variants() {
		a := th.Appliance
		buf := applianceAt(t, layout.StationPrinter, art.Printer, th, 0)
		for _, c := range []struct {
			dx, dy int
			want   pix.RGB
			role   string
		}{
			{2, 1, a.PrinterGlass, "the scanner glass"},
			{4, 0, a.PrinterTop, "the lid, east of its lit end"},
			{2, 3, a.PrinterPaper, "the stack"},
			{1, 2, a.PrinterTray, "the output bay"},
			{2, 4, a.PrinterBody, "the chassis"},
		} {
			if got := buf.At(px+c.dx, py+c.dy); got != c.want {
				t.Errorf("%s: %s is %v, want %v", th.Name, c.role, got, c.want)
			}
		}
	}
}

// Nobody stands at an empty floor's appliances, so they hold still.
func TestAnIdleApplianceHoldsStill(t *testing.T) {
	for station, p := range map[layout.Station]art.Piece{
		layout.StationVendingMachine: art.VendingMachine, layout.StationPrinter: art.Printer,
	} {
		rest := applianceAt(t, station, p, normal(), 0)
		for i := int64(1); i < 40; i++ {
			expectEqual(t, p.Name(), applianceAt(t, station, p, normal(), i*150), rest)
		}
	}
}

// A looping piece steps a frame each of its art's frame_ms and wraps; at rest
// it holds its first.
func TestALoopStepsItsFramesOnTheBeat(t *testing.T) {
	tree := testPack(t).Piece(art.ChristmasTree)
	n, ms := len(tree.Frames()), uint64(tree.FrameMS())
	if n < 2 || ms == 0 {
		t.Fatalf("%d frames of %d ms: nothing to step", n, ms)
	}
	for i := range 3 * n {
		for _, into := range []uint64{0, ms - 1} {
			if got := loopingFrame(tree, clock.BeatAtMS(uint64(i)*ms+into)); got != i%n {
				t.Errorf("step %d at %d ms shows frame %d, want %d", i, into, got, i%n)
			}
		}
	}
	if got := loopingFrame(tree, clock.Still.Beat(atHour(12))); got != 0 {
		t.Errorf("at rest it shows frame %d", got)
	}
	// A still piece has no frame to step by.
	if got := loopingFrame(testPack(t).Piece(art.Plant), clock.BeatAtMS(12_345)); got >= len(testPack(t).Piece(art.Plant).Frames()) {
		t.Errorf("frame %d of a plant", got)
	}
}

func TestSteamAnchorSitsWithinTheCoffeeMachineColumns(t *testing.T) {
	met := map[art.Piece]bool{}
	for _, s := range offices(t) {
		machine, ok := s.CoffeeMachine()
		if !ok {
			continue
		}
		for _, f := range s.Fixtures() {
			if f.Kind != layout.FixtureStation || f.Station != layout.StationPantryCounter {
				continue
			}
			met[f.Piece] = true
			if at := steamSpout(&f); at.X < machine.X || at.X >= machine.Right() {
				t.Errorf("%dx%d: steam rises from column %d, the machine spans %d to %d", s.BufW, s.BufH, at.X, machine.X, machine.Right())
			}
			// A built floor pins the counter by its box's corner, as its entry says.
			built := f
			built.Kind, built.At = layout.FixturePiece, f.TopLeft()
			if got, want := steamSpout(&built), steamSpout(&f); got != want {
				t.Errorf("%dx%d: pinned by its corner, the counter steams from %v, not %v", s.BufW, s.BufH, got, want)
			}
		}
	}
	if len(met) != 2 {
		t.Errorf("the sweep met %d counters, want both", len(met))
	}
}

// Three puffs rise a row a beat, a third of a cycle apart, fading as they go,
// each wiggling a column every other pair of beats.
func TestSteamRisesFadingInThreePuffs(t *testing.T) {
	ink, spout := normal().Effects.CoffeeSteam, layout.Point{X: 20, Y: 30}
	paint := func(ms uint64) *pix.Buffer {
		buf := pix.NewBuffer(40, 40, blank)
		paintSteam(buf, spout, clock.BeatAtMS(ms), ink, officeFurniture())
		return buf
	}
	// At the cycle's start the puffs are 0, 600 and 1200 ms into their rise.
	buf := paint(0)
	for _, c := range []struct{ x, y, phase int }{{20, 28, 0}, {20, 24, 600}, {20, 19, 1200}} {
		alpha := float32(1-float32(c.phase)/1800) * 0.55
		if want := pix.Blend(blank, ink, alpha); buf.At(c.x, c.y) != want {
			t.Errorf("puff %d ms in is %v at (%d,%d), want %v", c.phase, buf.At(c.x, c.y), c.x, c.y, want)
		}
	}
	// 250 ms on each has risen two rows and stands a column east.
	if buf := paint(250); buf.At(21, 26) == blank || buf.At(20, 28) != blank {
		t.Error("a puff does not rise and wiggle")
	}
	// The last 15% of its rise it is too faint to draw.
	n := 0
	for _, c := range paint(480).Pix() {
		if c != blank {
			n++
		}
	}
	if n != 2 {
		t.Errorf("%d puffs show, want 2: one is 1680 ms in", n)
	}
}

// A fixture paints at its own time: a fish tank at two beats shows two
// pictures, and the same beat the same one.
func TestAFixturePaintsOnTheBeat(t *testing.T) {
	paint := func(ms int64) *pix.Buffer {
		buf := pix.NewBuffer(60, 40, blank)
		paintFixture(alone(t, normal(), ms, &light.Lights{}), buf, &layout.Fixture{
			Kind: layout.FixtureFishTank, At: layout.Point{X: 30, Y: 20}, Furniture: layout.CatalogName(layout.FishTank),
		})
		return buf
	}
	expectEqual(t, "one beat", paint(1000+int64(clock.FullTick/time.Millisecond)-1), paint(1000))
	a, b := paint(0), paint(3000)
	same := true
	for i, c := range a.Pix() {
		same = same && b.Pix()[i] == c
	}
	if same {
		t.Error("the fish hold still")
	}
}

// sim/anchors.rs:183-199: the elevator shows the frame its walkers have it at.
func TestTheDoorShowsTheFrameItIsGiven(t *testing.T) {
	s := offices(t)[0]
	var door *layout.Fixture
	for _, f := range s.Fixtures() {
		if f.Kind == layout.FixtureDoor {
			door = &f
			break
		}
	}
	if door == nil {
		t.Fatal("no door")
	}
	for frame := range 3 {
		ctx := emptyOffice(t, s, normal(), atHour(0), sky.Clear)
		ctx.Door = frame
		got := pix.NewBuffer(s.BufW, s.BufH, blank)
		paintFixture(ctx, got, door)
		want := pix.NewBuffer(s.BufW, s.BufH, blank)
		art.Blit(ctx.Pack.Piece(art.Door).FrameAt(frame), door.TopLeft().X, door.TopLeft().Y, want)
		if !slices.Equal(got.Pix(), want.Pix()) {
			t.Errorf("door frame %d: pixels differ from the art", frame)
		}
	}
}

// withCup is ctx with its one desk's occupant holding a cup fetched ago before
// the context's now.
func withCup(ctx *Context, ago time.Duration) *Context {
	c := *ctx
	coffee := figure.NewCoffee()
	for id := range c.Agents.Agents {
		coffee.Record([]agent.ID{id}, c.Timing.Now.Add(-ago))
	}
	in := &figure.Input{
		Scene: c.Scene, Pack: c.Pack, Theme: c.Theme, Figures: &worldtest.Office().Figures, Signals: &worldtest.Office().Signals,
		Agents: c.Agents, Now: c.Timing.Now, Beat: c.Timing.Beat, Motion: clock.Full, Coffee: coffee,
	}
	c.Desks = figure.Desks(in)
	return &c
}

// deskAtMS is the desk of ctx on a blank buffer at ms.
func deskAtMS(ctx *Context, desk *layout.Fixture, ms int64) *pix.Buffer {
	c := *ctx
	c.Timing = clock.Full.Timing(atMS(ms))
	buf := pix.NewBuffer(120, 80, blank)
	paintFixture(&c, buf, desk)
	return buf
}

// pixel_painter/drawable.rs:675 only a steaming cup steams.
func TestOnlyASteamingCupSteams(t *testing.T) {
	ctx, desk := deskShowing(t, deskP, art.South, 0, nil, false)
	base := ctx.Timing.Now.UnixMilli()
	for name, tc := range map[string]struct {
		ago   time.Duration
		moves bool
	}{"cold": {2 * time.Minute, false}, "fresh": {10 * time.Second, true}} {
		cup := withCup(ctx, tc.ago)
		if cup.Desks[0].Cup == nil {
			t.Fatalf("%s: no cup", name)
		}
		rest := deskAtMS(cup, desk, base)
		differs := false
		for ms := int64(150); ms <= 1650; ms += 150 {
			if !reflect.DeepEqual(deskAtMS(cup, desk, base+ms).Pix(), rest.Pix()) {
				differs = true
			}
		}
		if differs != tc.moves {
			t.Errorf("%s cup: differs over time %v, want %v", name, differs, tc.moves)
		}
	}
}

// pack/lookup.rs:207-219 appliance_frame_index.
func TestApplianceFrame(t *testing.T) {
	s := testPack(t).Piece(art.VendingMachine)
	n, ms := len(s.Frames()), uint64(s.FrameMS())
	if n < 3 || ms == 0 {
		t.Fatalf("%d frames of %d ms", n, ms)
	}
	for _, at := range []uint64{0, ms, 5 * ms, 1234} {
		if got := applianceFrame(s, false, clock.BeatAtMS(at)); got != 0 {
			t.Errorf("idle at %d ms shows frame %d", at, got)
		}
	}
	for at, want := range map[uint64]int{0: 1, ms: 2, uint64(n-1) * ms: 1} {
		if got := applianceFrame(s, true, clock.BeatAtMS(at)); got != want {
			t.Errorf("busy at %d ms shows frame %d, want %d", at, got, want)
		}
	}
	if got := applianceFrame(testPack(t).Piece(art.Standing), true, clock.BeatAtMS(500)); got != 0 {
		t.Errorf("a one-frame sprite busy shows frame %d", got)
	}
}

// stationsOf is the appliance stations of an office, by kind.
func stationsOf(t *testing.T) map[layout.Station]layout.Fixture {
	t.Helper()
	for _, s := range offices(t) {
		out := map[layout.Station]layout.Fixture{}
		fixtures := s.Fixtures()
		for i := range fixtures {
			if f := fixtures[i]; f.Kind == layout.FixtureStation && isAppliance(f.Station) {
				out[f.Station] = f
			}
		}
		if len(out) == 2 {
			return out
		}
	}
	t.Fatal("no office has both appliances")
	return nil
}

// stationAt is f alone at ms, busy or not.
func stationAt(t *testing.T, f *layout.Fixture, busy bool, ms int64) *pix.Buffer {
	t.Helper()
	ctx := alone(t, normal(), ms, &light.Lights{})
	ctx.Busy = make([]bool, f.Waypoint+1)
	ctx.Busy[f.Waypoint] = busy
	buf := pix.NewBuffer(400, 400, blank)
	paintFixture(ctx, buf, f)
	return buf
}

// pixel_painter/tests.rs:4321 a busy loop is mostly away from rest.
func TestABusyLoopIsMostlyAwayFromRest(t *testing.T) {
	pack := testPack(t)
	for _, p := range []art.Piece{art.VendingMachine, art.Printer} {
		s := pack.Piece(p)
		rest, same := s.Frames()[0], 0
		for _, f := range s.Frames()[1:] {
			if reflect.DeepEqual(f, rest) {
				same++
			}
		}
		if loop := len(s.Frames()) - 1; same*2 >= loop {
			t.Errorf("%s: %d of %d loop frames equal rest", p.Name(), same, loop)
		}
	}
}

// pixel_painter/tests.rs:4353 a busy appliance animates.
func TestABusyApplianceAnimates(t *testing.T) {
	for station, f := range stationsOf(t) {
		rest := stationAt(t, &f, false, 0)
		busyMoves := false
		for ms := int64(0); ms <= 5850; ms += 150 {
			expectEqual(t, "idle", stationAt(t, &f, false, ms), rest)
			if !reflect.DeepEqual(stationAt(t, &f, true, ms).Pix(), rest.Pix()) {
				busyMoves = true
			}
		}
		if !busyMoves {
			t.Errorf("station %v busy never differs from idle", station)
		}
	}
}

// pixel_painter/tests.rs:4430 an occupied station plays its loop: Busy by the.
// waypoint's index reaches that station alone.
func TestAnOccupiedStationPlaysItsLoop(t *testing.T) {
	st := stationsOf(t)
	printer, vending := st[layout.StationPrinter], st[layout.StationVendingMachine]
	if printer.Waypoint == vending.Waypoint {
		t.Fatal("both appliances share a waypoint")
	}
	busy := make([]bool, max(printer.Waypoint, vending.Waypoint)+1)
	busy[printer.Waypoint] = true
	at := func(f *layout.Fixture, ms int64, busy []bool) *pix.Buffer {
		ctx := alone(t, normal(), ms, &light.Lights{})
		ctx.Busy = busy
		buf := pix.NewBuffer(400, 400, blank)
		paintFixture(ctx, buf, f)
		return buf
	}
	printerMoves := false
	for ms := int64(0); ms <= 5850; ms += 150 {
		if !reflect.DeepEqual(at(&printer, ms, busy).Pix(), at(&printer, ms, nil).Pix()) {
			printerMoves = true
		}
		expectEqual(t, "the vending machine", at(&vending, ms, busy), at(&vending, ms, nil))
	}
	if !printerMoves {
		t.Error("the occupied printer never leaves its idle frame")
	}
}

func isAppliance(s layout.Station) bool {
	return s == layout.StationVendingMachine || s == layout.StationPrinter
}

// The catalog's loop, busy and steam traits are the pieces paintFixture drew
// that way by kind (legacyPaintFixture).
func TestTheCatalogsLoopsAndBusyLoops(t *testing.T) {
	catalog := worldtest.Office().Pack.Catalog()
	looping := map[string]bool{}
	for _, d := range layout.PodDecors {
		looping[layout.CatalogName(d.Kind())] = true
	}
	for p := layout.PlantKindFicus; p <= layout.PlantKindSucculent; p++ {
		looping[layout.CatalogName(p.Kind())] = true
	}
	for name := range looping {
		if !catalog[name].Has(art.TraitLoop) {
			t.Errorf("%s is drawn looping but lacks the loop trait", name)
		}
	}
	busy := map[string]bool{
		layout.CatalogName(layout.VendingMachine): true, layout.CatalogName(layout.Printer): true,
	}
	steam := map[string]bool{layout.CatalogName(layout.Pantry): true, "pantry_counter_small": true}
	for name, e := range catalog {
		if got := e.Has(art.TraitBusy); got != busy[name] {
			t.Errorf("%s: busy trait %v, want %v", name, got, busy[name])
		}
		if got := e.Has(art.TraitSteam); got != steam[name] {
			t.Errorf("%s: steam trait %v, want %v", name, got, steam[name])
		}
	}
}
