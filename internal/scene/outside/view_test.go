package outside

import (
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
	"tuios-agent-floor/internal/scene/world/worldtest"
)

// viewWhere is the office theme's view with change made to a copy of it.
func viewWhere(change func(v *world.CitySky)) *world.View {
	view := worldtest.Office().Parts.View
	city := *view.CitySky
	change(&city)
	view.CitySky = &city
	return &view
}

// officeView and officeLight are the office theme's view and light.
func officeView() *world.View   { return &worldtest.Office().Parts.View }
func officeLight() *world.Light { return &worldtest.Office().Parts.Light }

// Every value the windows take from the theme's view shows in them: a view that
// changes one shows other windows at some hour, the day's sun, the low sun's
// blaze, the stars and the moon among them.
func TestEveryValueOfTheViewShowsInTheWindows(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	type moment struct {
		at      time.Time
		weather sky.Weather
	}
	moments := make([]moment, 0, 8)
	for _, at := range []time.Time{atHour(0), atHour(4), atHour(12), atHour(19), onDay(7, 4), onDay(8, 4), onDay(9, 4)} {
		moments = append(moments, moment{at, sky.Clear})
	}
	moments = append(moments, moment{atHour(12), sky.Rain})
	windows := func(view *world.View) []pix.RGB {
		var out []pix.RGB
		for _, m := range moments {
			mo := momentIn(th, clock.Full.Timing(m.at), m.weather)
			in := &Input{
				Moment: &mo, Wall: wall, Theme: th, View: view,
				Light: &worldtest.Office().Parts.Light, Window: officeWindow(),
			}
			for _, v := range Views(in) {
				v.Each(func(_, _, _ int, c pix.RGB) pix.RGB {
					out = append(out, c)
					return c
				})
			}
		}
		return out
	}
	office := windows(officeView())
	red := pix.RGB{R: 255}
	for _, c := range []struct {
		name   string
		change func(v *world.CitySky)
	}{
		{"sky_bands", func(v *world.CitySky) { v.SkyBands = 7 }},
		{"blaze_min", func(v *world.CitySky) { v.BlazeMin = 1 }},
		{"blaze_share", func(v *world.CitySky) { v.BlazeShare = 1 }},
		{"blaze", func(v *world.CitySky) { v.Blaze = pix.RGB{B: 255} }},
		{"blaze_lean", func(v *world.CitySky) { v.BlazeLean = [3]float32{0, 0, 1} }},
		{"horizon_at", func(v *world.CitySky) { v.HorizonAt = 0.3 }},
		{"star_color", func(v *world.CitySky) { v.StarColor = red }},
		{"star_alpha_max", func(v *world.CitySky) { v.StarAlphaMax = 1 }},
		{"star_sparsity", func(v *world.CitySky) { v.StarSparsity = 3 }},
		{"star_cycle_base_beats", func(v *world.CitySky) { v.StarCycleBaseBeats = 1 }},
		{"star_cycle_span_beats", func(v *world.CitySky) { v.StarCycleSpanBeats = 5 }},
		{"star_twinkle_shown", func(v *world.CitySky) { v.StarTwinkleShown = 10 }},
		{"star_twinkle_phases", func(v *world.CitySky) { v.StarTwinklePhases = 20 }},
		{"disc_radius", func(v *world.CitySky) { v.DiscRadius = 2 }},
		{"glow_radius", func(v *world.CitySky) { v.GlowRadius = 8 }},
		{"glow_alpha", func(v *world.CitySky) { v.GlowAlpha = 1 }},
		{"horizon_frac", func(v *world.CitySky) { v.HorizonFrac = 0.9 }},
		{"arc_rise_frac", func(v *world.CitySky) { v.ArcRiseFrac = 0.3 }},
		{"min_disc_vis", func(v *world.CitySky) { v.MinDiscVis = 0.01 }},
		{"horizon_fade", func(v *world.CitySky) { v.HorizonFade = 1 }},
		{"moon_shadow", func(v *world.CitySky) { v.MoonShadow = red }},
		// the stars keep to the rows the city's tallest plane leaves clear
		{"city_depths", func(v *world.CitySky) { v.CityDepths[2].BandPct = 20 }},
	} {
		if slices.Equal(windows(viewWhere(c.change)), office) {
			t.Errorf("a view whose %s is another shows the office's windows", c.name)
		}
	}
}

// A frame's sky resolves its tones without an allocation, its bands and halo
// tones held in place: all it allocates is the window run its disc sweeps,
// which layout lays out (Wall.Run).
func TestASkyResolvesItsTonesWithoutAnAllocation(t *testing.T) {
	th := normal()
	wall := WallOf(sceneOf(t, 140, 84))
	m := momentAt(th, atHour(12))
	view, lit := officeView(), officeLight()
	n := 0
	run := testing.AllocsPerRun(100, func() { n += wall.Run().Len() })
	if allocs := testing.AllocsPerRun(100, func() { n += skyOf(&m, th, view, lit, wall).n }); allocs > run {
		t.Errorf("resolving a frame's sky allocates %v times, its window run %v", allocs, run)
	}
}

// A frame's sky holds as many bands and halo tones as a theme may set.
func TestTheSkyHoldsEveryBandAndToneAThemeMaySet(t *testing.T) {
	for _, c := range []struct {
		of       reflect.Type
		field    string
		capacity int
	}{
		{reflect.TypeFor[world.CitySky](), "SkyBands", maxSkyBands},
		{reflect.TypeFor[world.Falloff](), "FalloffTones", maxHaloTones},
	} {
		f, ok := c.of.FieldByName(c.field)
		if !ok {
			t.Fatalf("%v has no field %s", c.of, c.field)
		}
		_, most, _ := strings.Cut(f.Tag.Get("range"), ",")
		if n, err := strconv.Atoi(most); err != nil || n > c.capacity {
			t.Errorf("a theme may set %s up to %q; the sky holds %d", c.field, most, c.capacity)
		}
	}
}
