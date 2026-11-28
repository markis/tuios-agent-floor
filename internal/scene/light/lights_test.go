package light

import (
	"testing"
	"time"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world/worldtest"
)

// desk is a desk away from every edge.
var desk = layout.Point{X: 40, Y: 30}

func testPack(t *testing.T) *art.Pack {
	t.Helper()
	p, err := art.LoadBundled()
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// momentAt is the moment at local hour under a clear sky.
func momentAt(hour int) *sky.Moment {
	t := clock.Full.Timing(time.Date(2026, 1, 2, hour, 0, 0, 0, time.UTC))
	parts := &worldtest.Office().Parts
	m := sky.Resolve(sky.At(t, sky.Clear), theme.ByName("normal"), &parts.View, &parts.Light, 0, t)
	return &m
}

// officeAt is a 192x80 office with nobody in it.
func officeAt(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(art.Bundled(), layout.Full(192, 80), nil, 0)
	if !ok {
		t.Fatal("192x80 must lay out")
	}
	return s
}

func TestEveryFacingLightsItsOwnDesksBulb(t *testing.T) {
	pack := testPack(t)
	for _, f := range []art.Facing{art.North, art.South, art.East, art.West} {
		want := pack.BulbOffset(f)
		if got := newDeskBulbs(pack).at(f); got != (offset{want.X, want.Y}) {
			t.Errorf("facing %d: bulb %+v, want %v", f, got, want)
		}
	}
}

// A bulb drawn above the desk's own row still lights its lamp, centered on it.
// The art-reading half of the Rust test (a raised bulb in desk.sprite reads as a
// negative row) is the art package's: here the offset is given.
func TestABulbAboveTheDeskRowStillLights(t *testing.T) {
	l := deskLights(desk, art.South, offset{4, -2}, 1, 1)
	if l.Lamp.Strength <= 0 {
		t.Fatalf("lamp strength %v", l.Lamp.Strength)
	}
	h, ok := l.Lamp.Light.(Halo)
	if !ok {
		t.Fatalf("a desk lamp throws a halo, got %T", l.Lamp.Light)
	}
	if h.Center.Y >= desk.Y || h.Center.X != desk.X+4 {
		t.Errorf("the pool centers at %+v, not on the raised bulb", h.Center)
	}
}

func TestADeskScreenGlowsOnStandbyOnlyWhereItFacesUs(t *testing.T) {
	if got := ScreenIdle(art.North, 1, 1); got != ScreenIdleMax {
		t.Errorf("back-turned desk at night: %v", got)
	}
	for _, f := range []art.Facing{art.South, art.East, art.West} {
		if ScreenIdle(f, 1, 1) != 0 {
			t.Errorf("facing %d glows", f)
		}
	}
	if got := ScreenIdle(art.North, 0.5, 0.2); got != float32(float32(ScreenIdleMax*0.5)*0.2) {
		t.Errorf("scaled by dark and room: %v", got)
	}
}

func TestTheSunSpillsThroughEveryWindowByDayAndNoneByNight(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	in := Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)}
	noon := Of(s, momentAt(12), pack, &in)
	if len(noon.Spills) != len(s.WindowBays()) || len(noon.Spills) == 0 {
		t.Fatalf("%d spills for %d windows", len(noon.Spills), len(s.WindowBays()))
	}
	for i, sp := range noon.Spills {
		if sp.Strength <= 0 {
			t.Errorf("spill %d strength %v", i, sp.Strength)
		}
	}
	if midnight := Of(s, momentAt(0), pack, &in); len(midnight.Spills) != 0 {
		t.Errorf("%d spills at midnight", len(midnight.Spills))
	}
}

// The lamps and the board's glow throw their light at night, scaled by the
// room's level, and an empty floor's lamps are dimmed, not off.
func TestAnEmptyFloorsLampsAreDimmedNotOff(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	beat := clock.BeatAtMS(0)
	lit := Of(s, momentAt(0), pack, &Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: beat})
	empty := Of(s, momentAt(0), pack, &Inputs{IndoorScale: 0.10, Neon: NeonVacant, Beat: beat})
	if len(empty.Desks) != len(s.HomeDesks) || len(empty.MonitorHalos) != 0 {
		t.Fatalf("%d desks, %d halos", len(empty.Desks), len(empty.MonitorHalos))
	}
	if len(lit.FloorLamps) != 1 || len(empty.FloorLamps) != 1 {
		t.Fatal("the lounge has a floor lamp")
	}
	if empty.FloorLamps[0].Strength <= 0 || empty.FloorLamps[0].Strength >= lit.FloorLamps[0].Strength {
		t.Errorf("floor lamp %v vs lit %v", empty.FloorLamps[0].Strength, lit.FloorLamps[0].Strength)
	}
	for i := range empty.Desks {
		e, l := empty.Desks[i].Lamp.Strength, lit.Desks[i].Lamp.Strength
		if e <= 0 || e >= l {
			t.Errorf("desk %d lamp %v vs lit %v", i, e, l)
		}
	}
}

func TestTheFloorLampHaloPoolsOnItsBase(t *testing.T) {
	s := officeAt(t)
	lights := Of(s, momentAt(0), testPack(t), &Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)})
	if s.Lounge == nil || len(lights.FloorLamps) != 1 {
		t.Fatal("a lounge with a lamp")
	}
	h := lights.FloorLamps[0].Light.(Halo)
	if h.Center.X != s.Lounge.FloorLamp.X || h.Radius != FloorLampRadius || h.Share != 1 {
		t.Errorf("halo %+v for lamp at %+v", h, s.Lounge.FloorLamp)
	}
	for _, f := range s.Fixtures() {
		if f.Kind == layout.FixtureFloorLamp && h.Center.Y != f.SortRow {
			t.Errorf("center row %d, lamp stands on %d", h.Center.Y, f.SortRow)
		}
	}
}

// The terminal sets the board's text, so the board hangs and throws its light.
func TestTheBoardHangsAndThrowsItsLightAtNight(t *testing.T) {
	s := officeAt(t)
	in := Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)}
	lights := Of(s, momentAt(0), testPack(t), &in)
	if lights.Neon.Strength <= 0 {
		t.Errorf("neon strength %v", lights.Neon.Strength)
	}
	g := lights.Neon.Light.(Glow)
	panel := s.BoardPanel()
	if g.At != (layout.Point{X: panel.X, Y: panel.Y}) || g.W != panel.W || g.H != panel.H || g.Reach != NeonHaloRadius {
		t.Errorf("glow %+v around %+v", g, panel)
	}
}

// The painter colors the tube by the levels its halo is thrown at.
func TestTheLightsCarryTheSignsOwnLevels(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	for _, neon := range []NeonLevels{NeonVacant, NeonFlash, NeonAlert} {
		if got := Of(s, momentAt(0), pack, &Inputs{IndoorScale: 1, Neon: neon}).NeonLevels; got != neon {
			t.Errorf("levels %+v, want %+v", got, neon)
		}
	}
}

// The two desk emitters go down with the room's level: dropping either factor makes
// that emitter's two readings equal.
func TestAnEmptiedFloorTakesBothDeskEmittersDownWithTheLevel(t *testing.T) {
	const vacant float32 = 0.10
	bulb := newDeskBulbs(testPack(t)).at(art.North)
	lit, empty := deskLights(desk, art.North, bulb, 1, 1), deskLights(desk, art.North, bulb, 1, vacant)
	if lit.Lamp.Strength != 1 || lit.ScreenIdle != ScreenIdleMax {
		t.Errorf("a lit floor's lamp is at %v, its screen at %v", lit.Lamp.Strength, lit.ScreenIdle)
	}
	for _, e := range []struct {
		what       string
		lit, empty float32
	}{{"lamp", lit.Lamp.Strength, empty.Lamp.Strength}, {"screen", lit.ScreenIdle, empty.ScreenIdle}} {
		if d := e.empty - e.lit*vacant; d > 1e-7 || d < -1e-7 {
			t.Errorf("an empty floor's %s is at %v against %v", e.what, e.empty, e.lit)
		}
	}
}

func TestTheNeonHaloThrowsTheSignsOwnLevels(t *testing.T) {
	s, pack, m := officeAt(t), testPack(t), momentAt(0)
	beat := clock.BeatAtMS(wallClockMS)
	for _, levels := range []NeonLevels{NeonCalm, NeonAlert, NeonVacant} {
		lights := Of(s, m, pack, &Inputs{IndoorScale: 1, Neon: levels, Beat: beat})
		if want := neonHaloStrength(levels, beat, m.Tones.Darkness); lights.Neon.Strength != want {
			t.Errorf("%+v: strength %v, want %v", levels, lights.Neon.Strength, want)
		}
	}
}

// One halo over each screen it is told of, on the row above its desk, at the column
// of the middle of the glass, in the hue of its work; none for a desk the layout
// lacks. Whose screens are lit, and which face us, is for the one who tells it
// (TestAMonitorHaloHangsOverEachLitScreenOnly in package scene).
func TestAMonitorHaloHangsOverEachScreenInItsHue(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	edit, read := pix.RGB{R: 250, G: 180, B: 60}, pix.RGB{R: 80, G: 160, B: 250}
	last := len(s.HomeDesks) - 1
	screens := []Screen{{Desk: last, Hue: read}, {Desk: 0, Hue: edit}, {Desk: -1, Hue: edit}, {Desk: last + 1, Hue: read}}
	for _, in := range []Inputs{
		{IndoorScale: 1, Neon: NeonRunning, Screens: screens},
		// Neither the room's level nor the hour is in a screen's light.
		{IndoorScale: 0.1, Neon: NeonVacant, Screens: screens},
	} {
		for _, hour := range []int{0, 12} {
			halos := Of(s, momentAt(hour), pack, &in).MonitorHalos
			if len(halos) != 2 {
				t.Fatalf("%d halos, want 2", len(halos))
			}
			for i, h := range halos {
				d := s.HomeDesks[screens[i].Desk].At
				want := Emitter{
					Kind: MonitorHalo, Light: Patch{Center: layout.Point{X: d.X + 6, Y: d.Y - 1}}, Strength: 0.8, Hue: screens[i].Hue,
				}
				if h != want {
					t.Errorf("halo %d: %+v, want %+v", i, h, want)
				}
			}
		}
	}
	if halos := Of(s, momentAt(0), pack, &Inputs{IndoorScale: 1}).MonitorHalos; len(halos) != 0 {
		t.Errorf("%d halos over no lit screen", len(halos))
	}
	top := (&layout.Scene{HomeDesks: []layout.HomeDesk{{At: layout.Point{X: 3}}}}).WithPack(pack)
	if c := monitorHalos(top, []Screen{{Hue: edit}})[0].Light; c != (Patch{Center: layout.Point{X: 9}}) {
		t.Errorf("over a desk on the canvas's first row: %+v", c)
	}
}

func TestAFloorWithNoLampLightsNone(t *testing.T) {
	s := officeAt(t)
	s.Lamps = nil
	l := Of(s, momentAt(0), testPack(t), &Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)})
	if len(l.FloorLamps) != 0 {
		t.Errorf("%d floor lamps with no Lamps", len(l.FloorLamps))
	}
}

func TestEachLampIsLit(t *testing.T) {
	s := officeAt(t)
	s.Lamps = []layout.Point{{X: 20, Y: 40}, {X: 90, Y: 55}}
	m := momentAt(0)
	const indoor = 0.5
	l := Of(s, m, testPack(t), &Inputs{IndoorScale: indoor, Neon: NeonRunning, Beat: clock.BeatAtMS(0)})
	if len(l.FloorLamps) != 2 {
		t.Fatalf("%d emitters for two lamps", len(l.FloorLamps))
	}
	want := float32(m.Tones.Darkness*floorLampGain) * indoor
	for i, e := range l.FloorLamps {
		h, ok := e.Light.(Halo)
		if e.Kind != FloorLamp || !ok || h.Center != s.Lamps[i] || h.Radius != FloorLampRadius || h.Share != 1 {
			t.Errorf("lamp %d: %+v", i, e)
		}
		if e.Strength != want {
			t.Errorf("lamp %d strength %v, want %v", i, e.Strength, want)
		}
	}
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return art.Bundled().Room() }
