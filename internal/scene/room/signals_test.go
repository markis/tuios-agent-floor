package room

import (
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// officeWith is the office theme with its signals changed by edit: a copy, so
// the shared one stays as it is.
func officeWith(edit func(*world.Signals)) *world.World {
	w := *worldtest.Office()
	edit(&w.Signals)
	return &w
}

// liveUnder is every sign a floor of c shows under w's theme, a frame at a time
// from t0 for d, and the last light.
func liveUnder(w *world.World, c crew, d time.Duration) ([]light.NeonLevels, lit) {
	var s State
	shown := make([]light.NeonLevels, 0, int(d/paintFrame))
	var last lit
	at := t0
	for range int(d / paintFrame) {
		at = at.Add(paintFrame)
		last = stepUnder(w, &s, c, at)
		shown = append(shown, last.neon)
	}
	return shown, last
}

// stepUnder steps s, a floor of c under w's theme, at now.
func stepUnder(w *world.World, s *State, c crew, now time.Time) lit {
	indoor, neon := s.Step(&w.Parts.Sign, &w.Parts.Light, &w.Signals, c.counts, c.occupied, clock.Full.Timing(now), now)
	return lit{indoor, neon}
}

// settledUnder is Settled of c under w's theme at now.
func settledUnder(w *world.World, c crew, now time.Time) lit {
	indoor, neon := Settled(&w.Parts.Sign, &w.Parts.Light, &w.Signals, c.counts, c.occupied, clock.Full.Timing(now))
	return lit{indoor, neon}
}

// partsWith is the office theme with copies of its sign and light changed by
// edit.
func partsWith(edit func(n *world.Neon, l *world.Falloff)) *world.World {
	w := *worldtest.Office()
	n, l := *w.Parts.Sign.Neon, *w.Parts.Light.Falloff
	edit(&n, &l)
	w.Parts.Sign.Neon, w.Parts.Light.Falloff = &n, &l
	return &w
}

// A floor's light is its theme's: how far a vacant floor dims and after how
// long, how fast it eases, its sign's moods, how long the sign takes into one,
// and when a starved tube stutters.
func TestAFloorsLightIsItsThemes(t *testing.T) {
	w := partsWith(func(n *world.Neon, l *world.Falloff) {
		l.VacancyMinLevel, l.VacancyDebounceMS, l.VacancyEaseTauMS = 0.3, 1000, 10
		n.Vacant, n.Running = world.NeonLevels{Alert: 0.2, Power: 0.4}, world.NeonLevels{Alert: 0, Power: 0.8}
		n.FadeMS, n.StutterMS, n.StutterFlashesMS = 400, 1000, [][2]int{{0, 500}}
	})
	n := w.Parts.Sign.Neon
	if got, want := settledUnder(w, nobody, inCycle(0)), (lit{0.3, light.NeonLevels(n.Vacant)}); got != want {
		t.Errorf("a vacant floor settles at %+v, want %+v", got, want)
	}
	if got, want := settledUnder(w, working, inCycle(0)), (lit{1, light.NeonLevels(n.Running)}); got != want {
		t.Errorf("a working floor settles at %+v, want %+v", got, want)
	}
	// Its debounce over and its quick ease run, a floor emptied live is at its
	// least, and its starved tube catches in the theme's one long flash.
	shown, last := liveUnder(w, nobody, 1500*time.Millisecond+2*400*time.Millisecond)
	if last.indoor != 0.3 {
		t.Errorf("an emptied floor ends at %v, want 0.3", last.indoor)
	}
	flashed := false
	for _, got := range shown {
		flashed = flashed || got == light.NeonLevels(n.Flash)
	}
	if !flashed {
		t.Error("the starved tube never caught in its flash")
	}
	// A mood lands as soon as the theme's fade is over.
	var s State
	stepUnder(w, &s, resting, t0)
	if got := stepUnder(w, &s, working, t0.Add(400*time.Millisecond)).neon; got == light.NeonLevels(n.Running) {
		t.Errorf("the sign landed on its mood in the frame it turned")
	}
	if got := stepUnder(w, &s, working, t0.Add(800*time.Millisecond)).neon; got != light.NeonLevels(n.Running) {
		t.Errorf("a fade of 400 ms is at %+v after it, want %+v", got, n.Running)
	}
}

// A theme without the neon's alert keeps its sign in its brand hue: someone
// waiting drives the tube as hard as the alert does, but never turns it, and
// every other mood is the theme's own.
func TestAThemeWithoutNeonAlertStaysBrand(t *testing.T) {
	w := officeWith(func(s *world.Signals) { s.NeonAlert = false })
	n := w.Parts.Sign.Neon
	brand := light.NeonLevels{Alert: 0, Power: n.Alert.Power}
	shown, last := liveUnder(w, waiting, heldFor+2*signFade)
	for i, got := range shown {
		if got.Alert != 0 {
			t.Fatalf("frame %d of someone waiting shows the alert at %v", i, got.Alert)
		}
	}
	if last != (lit{1, brand}) {
		t.Errorf("someone waiting, live, ends at %+v, want %+v", last, lit{1, brand})
	}
	for _, c := range []struct {
		crew crew
		want lit
	}{
		{waiting, lit{1, brand}},
		{working, lit{1, light.NeonLevels(n.Running)}},
		{resting, lit{1, light.NeonLevels(n.Calm)}},
		{nobody, lit{w.Parts.Light.Falloff.VacancyMinLevel, light.NeonLevels(n.Vacant)}},
	} {
		if got := settledUnder(w, c.crew, inCycle(0)); got != c.want {
			t.Errorf("%+v settles at %+v, want %+v", c.crew, got, c.want)
		}
	}
}

// A theme without the neon's dimming drives its tube at full power whoever is
// on the floor: a calm room and a vacant one alike, which never stutters, while
// the room's own light still dims and the alert still turns the sign.
func TestAThemeWithoutNeonDimStaysAtFullPower(t *testing.T) {
	w := officeWith(func(s *world.Signals) { s.NeonDim = false })
	n := w.Parts.Sign.Neon
	for _, c := range []crew{resting, nobody, leaving} {
		shown, last := liveUnder(w, c, heldFor+2*signFade+5*time.Second)
		for i, got := range shown {
			if got.Power != 1 {
				t.Fatalf("%+v: frame %d drives the tube at %v", c, i, got.Power)
			}
		}
		if want := (lit{1, light.NeonLevels{Alert: n.Calm.Alert, Power: 1}}); c.occupied && last != want {
			t.Errorf("%+v, live, ends at %+v, want %+v", c, last, want)
		}
		if !c.occupied && last.indoor != w.Parts.Light.Falloff.VacancyMinLevel {
			t.Errorf("a vacant floor's lamps end at %v, want them dimmed to %v", last.indoor, w.Parts.Light.Falloff.VacancyMinLevel)
		}
	}
	if got, want := settledUnder(w, nobody, inCycle(flashes[0][0])).neon, (light.NeonLevels{Alert: n.Vacant.Alert, Power: 1}); got != want {
		t.Errorf("a vacant floor settles its sign at %+v, want %+v", got, want)
	}
	if got := settledUnder(w, waiting, inCycle(0)).neon; got != light.NeonLevels(n.Alert) {
		t.Errorf("someone waiting settles the sign at %+v, want the alert %+v", got, n.Alert)
	}
}
