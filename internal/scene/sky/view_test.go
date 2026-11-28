package sky

import (
	"slices"
	"testing"

	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
	"tuios-office/internal/scene/world/worldtest"
)

// officeView and officeLight are the office theme's view and light.
func officeView() *world.View   { return &worldtest.Office().Parts.View }
func officeLight() *world.Light { return &worldtest.Office().Parts.Light }

// officeTint is the cast the office theme's view has w lend the ground.
func officeTint(w Weather) pix.RGB { return weatherGroundTint(w, &officeView().CitySky.GroundTints) }

// viewWhere is the office theme's view with change made to a copy of it.
func viewWhere(change func(v *world.CitySky)) *world.View {
	view := worldtest.Office().Parts.View
	city := *view.CitySky
	change(&city)
	view.CitySky = &city
	return &view
}

// lightWhere is the office theme's light with change made to a copy of it.
func lightWhere(change func(f *world.Falloff)) *world.Light {
	lit := worldtest.Office().Parts.Light
	falloff := *lit.Falloff
	change(&falloff)
	lit.Falloff = &falloff
	return &lit
}

// Every value the sky takes from the theme shows in the tones it resolves: a
// view, or a light, that changes one resolves other tones at some hour under
// some weather.
func TestTheSkyResolvesTheThemesValues(t *testing.T) {
	office := &worldtest.Office().Parts
	skies := make([]Sky, 0, 6*len(AllWeathers))
	for _, w := range AllWeathers {
		for _, h := range []int{0, 7, 12, 17, 19, 22} {
			skies = append(skies, atWith(atHour(h), w))
		}
	}
	tonesUnder := func(view *world.View, lit *world.Light) []Tones {
		out := make([]Tones, len(skies))
		for i, s := range skies {
			out[i] = Resolve(s, normal(), view, lit, 0, clockFull(atHour(0))).Tones
		}
		return out
	}
	want := tonesUnder(&office.View, &office.Light)
	tint := pix.RGB{R: 10, G: 200, B: 30}
	type change struct {
		name string
		view *world.View
		lit  *world.Light
	}
	cases := make([]change, 0, 7+len(AllWeathers))
	cases = append(cases, []change{
		{"sun_tint", viewWhere(func(v *world.CitySky) { v.SunTint = tint }), nil},
		{"night_ground_dim", viewWhere(func(v *world.CitySky) { v.NightGroundDim = 0.9 }), nil},
		{"daylight_ground_lift", viewWhere(func(v *world.CitySky) { v.DaylightGroundLift = 0.6 }), nil},
		{"object_wash_share", viewWhere(func(v *world.CitySky) { v.ObjectWashShare = 0.2 }), nil},
		{"star_min", viewWhere(func(v *world.CitySky) { v.StarMin = 0.5 }), nil},
		{"twilight_share", viewWhere(func(v *world.CitySky) { v.TwilightShare = 0 }), nil},
		{"spill_slant_max", nil, lightWhere(func(f *world.Falloff) { f.SpillSlantMax = 0.3 })},
	}...)
	for _, w := range AllWeathers {
		view := viewWhere(func(v *world.CitySky) { *groundTint(&v.GroundTints, w) = tint })
		cases = append(cases, change{"ground_tints." + w.Name(), view, nil})
	}
	for _, c := range cases {
		view, lit := c.view, c.lit
		if view == nil {
			view = &office.View
		}
		if lit == nil {
			lit = &office.Light
		}
		if slices.Equal(tonesUnder(view, lit), want) {
			t.Errorf("a theme whose %s is another resolves the office's tones", c.name)
		}
	}
	// Each weather's cast is the view's own for that weather.
	for _, w := range AllWeathers {
		view := viewWhere(func(v *world.CitySky) { *groundTint(&v.GroundTints, w) = tint })
		for _, other := range AllWeathers {
			got := Resolve(atWith(atHour(12), other), normal(), view, &office.Light, 0, clockFull(atHour(12))).Tones.GroundTint
			if (got == tint) != (other == w) {
				t.Errorf("with the view's %s tint changed, the ground under %s is %v", w, other, got)
			}
		}
	}
	// The sky reaches its horizon's color the view's HorizonAt down the glass.
	if got := HorizonShare(viewWhere(func(v *world.CitySky) { v.HorizonAt = 0.35 }), 3.5, 10); got != 1 {
		t.Errorf("with the horizon at 0.35, 3.5 rows down a glass of 10 is %v of the way to it, want 1", got)
	}
}

// groundTint is the field of t that tints the ground under w.
func groundTint(t *world.GroundTints, w Weather) *pix.RGB {
	return [...]*pix.RGB{
		Clear: &t.Clear, Rain: &t.Rain, Storm: &t.Storm, Snow: &t.Snow,
		Fog: &t.Fog, Overcast: &t.Overcast, Windy: &t.Windy, Smog: &t.Smog,
	}[w]
}

// A sky with no city resolves the tones a city-sky of the same sky's values
// does: the washes, the casts and the stars are the sky's, not the city's.
func TestASkyWithNoCityResolvesItsSkysTones(t *testing.T) {
	s := officeView().CitySky.Sky
	bare := &world.View{Kind: "sky", Sky: &s}
	th := theme.ByName("dracula")
	for _, h := range []int{0, 6, 12, 18, 21} {
		for w := Clear; w <= Smog; w++ {
			at := atWith(atHour(h), w)
			if got, want := ResolveTones(at, th, bare, officeLight()), ResolveTones(at, th, officeView(), officeLight()); got != want {
				t.Errorf("at %d:00 under %v: %+v, want the city-sky's %+v", h, w, got, want)
			}
		}
	}
	for _, gy := range []float32{0, 3, 9, 40} {
		if got, want := HorizonShare(bare, gy, 30), HorizonShare(officeView(), gy, 30); got != want {
			t.Errorf("HorizonShare at %v: %v, want %v", gy, got, want)
		}
	}
}
