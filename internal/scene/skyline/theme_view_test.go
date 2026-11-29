package skyline

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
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

// officeView is the office theme's view.
func officeView() *world.View { return &worldtest.Office().Parts.View }

// Every value the city takes from the theme's view shows in it: a view that
// changes one draws another city by day or by night, from the ground or the top
// floor.
func TestEveryValueOfTheViewShowsInTheCity(t *testing.T) {
	pack, th := bundled(t), normal()
	const runW, glassH = 400, 24
	city := func(view *world.View) []art.Pixel {
		var out []art.Pixel
		for _, now := range []time.Time{atHour(12), atHour(23)} {
			tones := tonesAt(th, now)
			for _, altitude := range []float32{0, 1} {
				var c Cache
				s := c.Strip(&Input{Pack: pack, RunW: runW, GlassH: glassH, Altitude: altitude, Tones: &tones, Theme: th, View: view})
				out = append(out, s.px...)
			}
		}
		return out
	}
	office := city(officeView())
	type change struct {
		name   string
		change func(v *world.CitySky)
	}
	cases := make([]change, 0, 12+7*len(Planes))
	cases = append(cases, []change{
		{"lit_day_pct", func(v *world.CitySky) { v.LitDayPct = 30 }},
		{"lit_day_glow", func(v *world.CitySky) { v.LitDayGlow = 1 }},
		{"dark_glass_tone", func(v *world.CitySky) { v.DarkGlassTone = 0 }},
		{"blink_off_in", func(v *world.CitySky) { v.BlinkOffIn = 2 }},
		{"beacon_red", func(v *world.CitySky) { v.BeaconRed = pix.RGB{B: 255} }},
		{"beacon_in", func(v *world.CitySky) { v.BeaconIn = 1 }},
		{"block_w", func(v *world.CitySky) { v.BlockW = [2]int{6, 9} }},
		{"block_h_pct", func(v *world.CitySky) { v.BlockHPct = [2]int{10, 20} }},
		{"west_jitter", func(v *world.CitySky) { v.WestJitter = 64 }},
		{"material_stops.shade", func(v *world.CitySky) { v.MaterialStops.Shade = -4 }},
		{"material_stops.roof", func(v *world.CitySky) { v.MaterialStops.Roof = 4 }},
		{"material_stops.detail", func(v *world.CitySky) { v.MaterialStops.Detail = 3 }},
	}...)
	for i := range Planes {
		d := func(v *world.CitySky) *world.CityDepth { return &v.CityDepths[i] }
		cases = append(cases,
			change{fmt.Sprintf("city_depths[%d].salt", i), func(v *world.CitySky) { d(v).Salt++ }},
			change{fmt.Sprintf("city_depths[%d].lift", i), func(v *world.CitySky) { d(v).Lift += 3 }},
			change{fmt.Sprintf("city_depths[%d].haze", i), func(v *world.CitySky) { d(v).Haze = 0.9 }},
			change{fmt.Sprintf("city_depths[%d].lit_night_pct", i), func(v *world.CitySky) { d(v).LitNightPct = 95 }},
			change{fmt.Sprintf("city_depths[%d].band_pct", i), func(v *world.CitySky) { d(v).BandPct -= 10 }},
			change{fmt.Sprintf("city_depths[%d].altitude_pct", i), func(v *world.CitySky) { d(v).AltitudePct = 80 }},
			change{fmt.Sprintf("city_depths[%d].gap", i), func(v *world.CitySky) { d(v).Gap = [2]int{8, 9} }},
		)
	}
	for _, c := range cases {
		if slices.Equal(city(viewWhere(c.change)), office) {
			t.Errorf("a view whose %s is another draws the office's city", c.name)
		}
	}
	// No building of the office's pack draws a mullion, so its stop shows only in
	// a plane's colors.
	tones := tonesAt(th, atHour(12))
	mullion := func(view *world.View) pix.RGB {
		c := colorsOf(view.CitySky, Near, &tones, th)
		return c.material(art.Mullion)
	}
	if mullion(viewWhere(func(v *world.CitySky) { v.MaterialStops.Mullion = 2 })) == mullion(officeView()) {
		t.Error("a view whose material_stops.mullion is another colors the office's mullions")
	}
}
