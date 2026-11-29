package light

import (
	"testing"
	"time"

	"tuios-agent-floor/assets"
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// desk is a desk away from every edge.
var desk = layout.Point{X: 40, Y: 30}

func testPack(t *testing.T) *art.Pack {
	t.Helper()
	p, err := art.LoadPack(assets.FS, "themes/office")
	if err != nil {
		t.Fatal(err)
	}
	return p
}

// officeLight is the office theme's light, which the tests' lights are thrown in.
func officeLight() *world.Light { return &worldtest.Office().Parts.Light }

// officeNeon is the office theme's sign.
func officeNeon() *world.Neon { return worldtest.Office().Parts.Sign.Neon }

// inOffice is in, under the office theme's light, sign and signals.
func inOffice(in *Inputs) *Inputs {
	w := worldtest.Office()
	in.Light, in.Sign, in.Signals = &w.Parts.Light, &w.Parts.Sign, &w.Signals
	return in
}

// momentAt is the moment at local hour under a clear sky.
func momentAt(hour int) *sky.Moment {
	t := clock.Full.Timing(time.Date(2026, 1, 2, hour, 0, 0, 0, time.UTC))
	parts := &worldtest.Office().Parts
	m := sky.Resolve(sky.At(t, sky.Clear), worldtest.Variant("normal"), &parts.View, &parts.Light, 0, t)
	return &m
}

// officeAt is a 192x80 office with nobody in it.
func officeAt(t *testing.T) *layout.Scene {
	t.Helper()
	s, ok := layout.Compute(worldtest.Office().Pack, layout.Full(192, 80), nil, 0)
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
	l := deskLights(officeLight(), desk, art.South, offset{4, -2}, 1, 1)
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
	lit := officeLight()
	most := lit.Falloff.ScreenIdleMax
	if got := ScreenIdle(lit, art.North, 1, 1); got != most {
		t.Errorf("back-turned desk at night: %v", got)
	}
	for _, f := range []art.Facing{art.South, art.East, art.West} {
		if ScreenIdle(lit, f, 1, 1) != 0 {
			t.Errorf("facing %d glows", f)
		}
	}
	if got := ScreenIdle(lit, art.North, 0.5, 0.2); got != float32(float32(most*0.5)*0.2) {
		t.Errorf("scaled by dark and room: %v", got)
	}
}

func TestTheSunSpillsThroughEveryWindowByDayAndNoneByNight(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	in := inOffice(&Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)})
	noon := Of(s, momentAt(12), pack, in)
	if len(noon.Spills) != len(s.WindowBays()) || len(noon.Spills) == 0 {
		t.Fatalf("%d spills for %d windows", len(noon.Spills), len(s.WindowBays()))
	}
	for i, sp := range noon.Spills {
		if sp.Strength <= 0 {
			t.Errorf("spill %d strength %v", i, sp.Strength)
		}
	}
	if midnight := Of(s, momentAt(0), pack, in); len(midnight.Spills) != 0 {
		t.Errorf("%d spills at midnight", len(midnight.Spills))
	}
}

// The lamps and the board's glow throw their light at night, scaled by the
// room's level, and an empty floor's lamps are dimmed, not off.
func TestAnEmptyFloorsLampsAreDimmedNotOff(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	beat := clock.BeatAtMS(0)
	lit := Of(s, momentAt(0), pack, inOffice(&Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: beat}))
	empty := Of(s, momentAt(0), pack, inOffice(&Inputs{IndoorScale: 0.10, Neon: NeonVacant, Beat: beat}))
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
	lights := Of(s, momentAt(0), testPack(t), inOffice(&Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)}))
	if s.Lounge == nil || len(lights.FloorLamps) != 1 {
		t.Fatal("a lounge with a lamp")
	}
	h := lights.FloorLamps[0].Light.(Halo)
	if h.Center.X != s.Lounge.FloorLamp.X || h.Radius != officeLight().Falloff.FloorLampRadius || h.Share != 1 {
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
	lights := Of(s, momentAt(0), testPack(t), inOffice(&Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)}))
	if lights.Neon.Strength <= 0 {
		t.Errorf("neon strength %v", lights.Neon.Strength)
	}
	g := lights.Neon.Light.(Glow)
	panel := s.BoardPanel()
	if g.At != (layout.Point{X: panel.X, Y: panel.Y}) || g.W != panel.W || g.H != panel.H || g.Reach != officeNeon().HaloRadius {
		t.Errorf("glow %+v around %+v", g, panel)
	}
}

// The painter colors the tube by the levels its halo is thrown at.
func TestTheLightsCarryTheSignsOwnLevels(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	for _, neon := range []NeonLevels{NeonVacant, NeonFlash, NeonAlert} {
		if got := Of(s, momentAt(0), pack, inOffice(&Inputs{IndoorScale: 1, Neon: neon})).NeonLevels; got != neon {
			t.Errorf("levels %+v, want %+v", got, neon)
		}
	}
}

// The two desk emitters go down with the room's level: dropping either factor makes
// that emitter's two readings equal.
func TestAnEmptiedFloorTakesBothDeskEmittersDownWithTheLevel(t *testing.T) {
	const vacant float32 = 0.10
	bulb := newDeskBulbs(testPack(t)).at(art.North)
	lit, empty := deskLights(officeLight(), desk, art.North, bulb, 1, 1), deskLights(officeLight(), desk, art.North, bulb, 1, vacant)
	if lit.Lamp.Strength != 1 || lit.ScreenIdle != officeLight().Falloff.ScreenIdleMax {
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
		lights := Of(s, m, pack, inOffice(&Inputs{IndoorScale: 1, Neon: levels, Beat: beat}))
		if want := neonHaloStrength(officeNeon(), levels, beat, m.Tones.Darkness); lights.Neon.Strength != want {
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
			halos := Of(s, momentAt(hour), pack, inOffice(&in)).MonitorHalos
			if len(halos) != 2 {
				t.Fatalf("%d halos, want 2", len(halos))
			}
			for i, h := range halos {
				d := s.HomeDesks[screens[i].Desk].At
				want := Emitter{
					Kind: MonitorHalo, Light: patchAt(layout.Point{X: d.X + 6, Y: d.Y - 1}), Strength: 0.8, Hue: screens[i].Hue,
				}
				if h != want {
					t.Errorf("halo %d: %+v, want %+v", i, h, want)
				}
			}
		}
	}
	if halos := Of(s, momentAt(0), pack, inOffice(&Inputs{IndoorScale: 1})).MonitorHalos; len(halos) != 0 {
		t.Errorf("%d halos over no lit screen", len(halos))
	}
	top := (&layout.Scene{HomeDesks: []layout.HomeDesk{{At: layout.Point{X: 3}}}}).WithPack(pack)
	if c := monitorHalos(top, officeLight().Falloff, []Screen{{Hue: edit}})[0].Light; c != patchAt(layout.Point{X: 9}) {
		t.Errorf("over a desk on the canvas's first row: %+v", c)
	}
}

// The lights are thrown in the theme's own light: a theme whose every value
// differs from the office's gets its own lamps, halos and spill.
func TestTheLightsAreTheThemesOwn(t *testing.T) {
	s, pack, m := officeAt(t), testPack(t), momentAt(7) // the lamps lit and the sun in
	fall := *officeLight().Falloff
	fall.FloorLampRadius, fall.DeskLampRadius, fall.FloorLampGain, fall.DeskLampMax = 4, 2, 0.3, 0.25
	fall.ScreenIdleMax, fall.MonitorHaloIntensity, fall.MonitorHaloW, fall.MonitorHaloH = 0.35, 0.6, 3, 1
	fall.MonitorHaloShare, fall.SpillSill, fall.SpillDepth, fall.SpillMaxWiden = 0.45, 0.2, 5, 1
	in := inOffice(&Inputs{IndoorScale: 1, Neon: NeonRunning, Screens: []Screen{{Desk: 0}}})
	in.Light = &world.Light{Kind: "falloff", Falloff: &fall}
	l, dark := Of(s, m, pack, in), m.Tones.Darkness
	if m.Tones.Sunlight <= 0 || dark <= 0 {
		t.Fatalf("07:00 has sunlight %v and darkness %v", m.Tones.Sunlight, dark)
	}

	lamp := Emitter{Kind: FloorLamp, Light: Halo{Center: s.Lamps[0], Radius: 4, Share: 1}, Strength: dark * 0.3}
	if l.FloorLamps[0] != lamp {
		t.Errorf("floor lamp %+v, want %+v", l.FloorLamps[0], lamp)
	}
	for i, d := range l.Desks {
		if h := d.Lamp.Light.(Halo); h != (Halo{Center: h.Center, Radius: 2, Share: 0.25}) {
			t.Errorf("desk %d's lamp %+v", i, h)
		}
		if f := s.HomeDesks[i].Facing; f == art.North && d.ScreenIdle != 0.35*dark {
			t.Errorf("desk %d's standby screen at %v, darkness %v", i, d.ScreenIdle, dark)
		}
	}
	h := l.MonitorHalos[0]
	if p := h.Light.(Patch); p != (Patch{Center: p.Center, W: 3, H: 1, Share: 0.45}) || h.Strength != 0.6 {
		t.Errorf("monitor halo %+v", h)
	}
	for i, sp := range l.Spills {
		got := sp.Light.(Spill)
		if want := (Spill{X: got.X, W: got.W, Top: got.Top, Slant: got.Slant, Depth: 5, Widen: 1}); got != want {
			t.Errorf("spill %d: %+v", i, got)
		}
		if sp.Strength != 0.2*m.Tones.Sunlight {
			t.Errorf("spill %d at %v, sunlight %v", i, sp.Strength, m.Tones.Sunlight)
		}
	}
}

// The neon's halo is the theme's sign's: its reach, its brand and alert
// strengths, and the level its tube is starved at.
func TestTheNeonHaloIsTheThemesOwn(t *testing.T) {
	s, pack, m := officeAt(t), testPack(t), momentAt(0)
	neon := *officeNeon()
	// No breath and no daylight, so the halo is thrown at its strengths.
	neon.HaloRadius, neon.HaloBrand, neon.HaloAlert = 3, 0.3, 0.4
	neon.BreathFloor, neon.AlertBreathFloor, neon.DaylightMin = 1, 1, 1
	neon.Vacant.Power = 0.5
	in := inOffice(&Inputs{IndoorScale: 1})
	in.Sign = &world.Sign{Kind: "neon", Neon: &neon}
	for _, c := range []struct {
		levels NeonLevels
		want   float32
	}{{NeonRunning, 0.3}, {NeonAlert, 0.4}, {NeonLevels{Power: 0.75}, 0.15}, {NeonLevels{Power: 0.5}, 0}} {
		in.Neon = c.levels
		l := Of(s, m, pack, in)
		if g := l.Neon.Light.(Glow); g.Reach != 3 || l.Neon.Strength != c.want {
			t.Errorf("a neon at %+v throws %+v at %v, want a reach of 3 at %v", c.levels, g, l.Neon.Strength, c.want)
		}
	}
}

// A theme without the halo signal throws none over a lit screen, whatever the
// hour and the room's level; the office throws one over each.
func TestAThemeWithoutHaloThrowsNone(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	signals := worldtest.Office().Signals
	signals.Halo = false
	screens := []Screen{{Desk: 0, Hue: pix.RGB{R: 250, G: 180, B: 60}}, {Desk: len(s.HomeDesks) - 1}}
	for _, hour := range []int{0, 12} {
		for _, indoor := range []float32{1, 0.1} {
			in := inOffice(&Inputs{IndoorScale: indoor, Neon: NeonRunning, Screens: screens})
			if got := Of(s, momentAt(hour), pack, in).MonitorHalos; len(got) != len(screens) {
				t.Fatalf("the office throws %d halos over %d lit screens", len(got), len(screens))
			}
			in.Signals = &signals
			if got := Of(s, momentAt(hour), pack, in).MonitorHalos; len(got) != 0 {
				t.Errorf("at %d:00, indoor %v: %d halos without the signal", hour, indoor, len(got))
			}
		}
	}
}

// A theme without the idle-dim signal never dims: a vacant floor's lamps, desk
// lamps and screens are as an occupied one's, and no screen glows on standby.
// The office dims both.
func TestAThemeWithoutIdleDimNeverDims(t *testing.T) {
	s, pack, m := officeAt(t), testPack(t), momentAt(0)
	signals := worldtest.Office().Signals
	signals.IdleDim = false
	lightsAt := func(indoor float32, signals *world.Signals) Lights {
		in := inOffice(&Inputs{IndoorScale: indoor, Neon: NeonRunning})
		in.Signals = signals
		return Of(s, m, pack, in)
	}
	officeLit, officeVacant := lightsAt(1, &worldtest.Office().Signals), lightsAt(0.1, &worldtest.Office().Signals)
	if officeVacant.FloorLamps[0].Strength >= officeLit.FloorLamps[0].Strength {
		t.Fatal("the office does not dim its vacant floor's lamp")
	}
	standby := 0
	for _, d := range officeLit.Desks {
		if d.ScreenIdle > 0 {
			standby++
		}
	}
	if standby == 0 {
		t.Fatal("no office screen glows on standby at night")
	}
	lit, vacant := lightsAt(1, &signals), lightsAt(0.1, &signals)
	if len(lit.FloorLamps) == 0 || len(lit.FloorLamps) != len(vacant.FloorLamps) {
		t.Fatalf("%d and %d floor lamps", len(lit.FloorLamps), len(vacant.FloorLamps))
	}
	for i := range lit.FloorLamps {
		if lit.FloorLamps[i] != vacant.FloorLamps[i] || lit.FloorLamps[i] != officeLit.FloorLamps[i] {
			t.Errorf("floor lamp %d: %+v vacant, %+v lit, %+v in the lit office",
				i, vacant.FloorLamps[i], lit.FloorLamps[i], officeLit.FloorLamps[i])
		}
	}
	for i := range lit.Desks {
		if lit.Desks[i].Lamp != vacant.Desks[i].Lamp || lit.Desks[i].Lamp != officeLit.Desks[i].Lamp {
			t.Errorf("desk %d's lamp: %+v vacant, %+v lit", i, vacant.Desks[i].Lamp, lit.Desks[i].Lamp)
		}
		if lit.Desks[i].ScreenIdle != 0 || vacant.Desks[i].ScreenIdle != 0 {
			t.Errorf("desk %d's screen glows on standby at %v lit, %v vacant",
				i, lit.Desks[i].ScreenIdle, vacant.Desks[i].ScreenIdle)
		}
	}
}

func TestAFloorWithNoLampLightsNone(t *testing.T) {
	s := officeAt(t)
	s.Lamps = nil
	l := Of(s, momentAt(0), testPack(t), inOffice(&Inputs{IndoorScale: 1, Neon: NeonRunning, Beat: clock.BeatAtMS(0)}))
	if len(l.FloorLamps) != 0 {
		t.Errorf("%d floor lamps with no Lamps", len(l.FloorLamps))
	}
}

func TestEachLampIsLit(t *testing.T) {
	s := officeAt(t)
	s.Lamps = []layout.Point{{X: 20, Y: 40}, {X: 90, Y: 55}}
	m := momentAt(0)
	const indoor = 0.5
	l := Of(s, m, testPack(t), inOffice(&Inputs{IndoorScale: indoor, Neon: NeonRunning, Beat: clock.BeatAtMS(0)}))
	if len(l.FloorLamps) != 2 {
		t.Fatalf("%d emitters for two lamps", len(l.FloorLamps))
	}
	fall := officeLight().Falloff
	want := float32(m.Tones.Darkness*fall.FloorLampGain) * indoor
	for i, e := range l.FloorLamps {
		h, ok := e.Light.(Halo)
		if e.Kind != FloorLamp || !ok || h.Center != s.Lamps[i] || h.Radius != fall.FloorLampRadius || h.Share != 1 {
			t.Errorf("lamp %d: %+v", i, e)
		}
		if e.Strength != want {
			t.Errorf("lamp %d strength %v, want %v", i, e.Strength, want)
		}
	}
}

// officeRoom is the office theme's room, which the bundled pack holds and the
// tests' offices are laid out in.
func officeRoom() *art.Room { return worldtest.Office().Pack.Room() }

// A sign of art has no tube, so it throws no halo, whatever its levels and the
// hour.
func TestASignOfArtThrowsNoHalo(t *testing.T) {
	s, pack := officeAt(t), testPack(t)
	in := inOffice(&Inputs{IndoorScale: 1})
	in.Sign = &world.Sign{Kind: "sprite", Sprite: &world.SpriteSign{Sprite: "board", Ink: "ui.neon_brand", AlertInk: "ui.neon_alert"}}
	for _, hour := range []int{0, 12} {
		for _, levels := range []NeonLevels{NeonRunning, NeonAlert, {}} {
			in.Neon = levels
			if l := Of(s, momentAt(hour), pack, in); l.Neon.Strength != 0 {
				t.Errorf("at %d:00 a sign of art at %+v throws a halo of %v", hour, levels, l.Neon.Strength)
			}
		}
	}
}
