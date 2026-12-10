package clouds

import (
	"fmt"
	"slices"
	"testing"

	"tuios-agent-floor/internal/scene/clock"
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

// Every value the clouds take from the theme's view shows in them: a view that
// changes one paints other clouds by day, at sunset or by night.
func TestEveryValueOfTheViewShowsInTheClouds(t *testing.T) {
	// Wide glass on purpose: the farthest clouds must show past the nearer ones
	// for the sky mix at depth 0 to be visible at all.
	wall := wallAt(t, 240, 120)
	behind := pix.RGB{R: 90, G: 140, B: 220}
	clouds := func(view *world.View) []pix.RGB {
		var out []pix.RGB
		for _, hh := range []int{12, 19, 23} {
			now := at(clock.Full, hh, 0, 0)
			// a far, a mid and a near slice in turn
			cpu := history(now.Now, 0)
			for i := range cpu {
				cpu[i].Busy = [...]float32{0.2, 0.5, 0.9}[i%3]
			}
			var c Cache
			l := settledUnder(t, &c, &Input{Moment: clearAt(now), Wall: wall, CPU: cpu, View: view})
			for _, v := range painted(l, wall, behind, never) {
				v.Each(func(_, _, _ int, got pix.RGB) pix.RGB {
					out = append(out, got)
					return got
				})
			}
		}
		return out
	}
	office := clouds(officeView())
	red := pix.RGB{R: 255}
	type change struct {
		name   string
		change func(v *world.CitySky)
	}
	cases := make([]change, 0, 6+4*3)
	cases = append(cases, []change{
		{"city_glow", func(v *world.CitySky) { v.CityGlow = red }},
		{"city_glow_step", func(v *world.CitySky) { v.CityGlowStep = 0.9 }},
		{"glow_night", func(v *world.CitySky) { v.GlowNight = 1 }},
		{"glow_grain", func(v *world.CitySky) { v.GlowGrain = 2 }},
		{"glow_share", func(v *world.CitySky) { v.GlowShare = 0.1 }},
		// the clouds keep above the rows the city's tallest plane rises into
		{"city_depths", func(v *world.CitySky) { v.CityDepths[2].BandPct = 20 }},
	}...)
	for i := range 3 {
		cases = append(cases,
			change{fmt.Sprintf("cloud_day[%d]", i), func(v *world.CitySky) { v.CloudDay[i] = red }},
			change{fmt.Sprintf("cloud_sunset[%d]", i), func(v *world.CitySky) { v.CloudSunset[i] = red }},
			change{fmt.Sprintf("cloud_night[%d]", i), func(v *world.CitySky) { v.CloudNight[i] = red }},
			change{fmt.Sprintf("cloud_sky_mix[%d]", i), func(v *world.CitySky) { v.CloudSkyMix[i] = 1 - v.CloudSkyMix[i] }},
		)
	}
	for _, c := range cases {
		if slices.Equal(clouds(viewWhere(c.change)), office) {
			t.Errorf("a view whose %s is another paints the office's clouds", c.name)
		}
	}
}
