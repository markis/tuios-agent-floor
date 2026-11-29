package outside_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/outside"
	"tuios-agent-floor/internal/scene/rng"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's view holds the window view's own values: the sky's bands
// and blaze, the stars, and the sun and the moon.
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	v := w.Parts.View.CitySky
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"sky_bands", v.SkyBands, outside.SkyBands},
		{"blaze_min", v.BlazeMin, outside.BlazeMin},
		{"blaze_share", v.BlazeShare, outside.BlazeShare},
		{"blaze", v.Blaze, outside.Blaze},
		{"blaze_lean", v.BlazeLean, outside.BlazeLean},
		{"star_color", v.StarColor, outside.StarColor},
		{"star_alpha_max", v.StarAlphaMax, outside.StarAlphaMax},
		{"star_sparsity", v.StarSparsity, outside.StarSparsity},
		{"star_cycle_base_beats", v.StarCycleBaseBeats, outside.StarCycleBaseBeats},
		{"star_cycle_span_beats", v.StarCycleSpanBeats, outside.StarCycleSpanBeats},
		{"disc_radius", v.DiscRadius, outside.DiscRadius},
		{"glow_radius", v.GlowRadius, outside.GlowRadius},
		{"glow_alpha", v.GlowAlpha, outside.GlowAlpha},
		{"horizon_frac", v.HorizonFrac, outside.HorizonFrac},
		{"arc_rise_frac", v.ArcRiseFrac, outside.ArcRiseFrac},
		{"min_disc_vis", v.MinDiscVis, outside.MinDiscVis},
		{"horizon_fade", v.HorizonFade, outside.HorizonFade},
		{"moon_shadow", v.MoonShadow, outside.MoonShadow},
	} {
		if c.got != c.want {
			t.Errorf("view %s is %v, want %v", c.name, c.got, c.want)
		}
	}
	theTwinkleIsTodays(t, v)
}

// theTwinkleIsTodays checks that the view's twinkle, its cycle and the phases a
// star shows in, has every star shine on the beats it shone on before the view
// held it, and that the painter, under the office theme's view, agrees.
func theTwinkleIsTodays(t *testing.T, v *world.CitySky) {
	t.Helper()
	for y := range 8 {
		for x := range 48 {
			seed := outside.StarSeed(x, y)
			cycle := uint64(v.StarCycleBaseBeats) + seed%uint64(v.StarCycleSpanBeats)
			for ms := uint64(0); ms < 200_000; ms += 3 * clock.FullTickMS {
				phase := ms / (cycle * clock.FullTickMS)
				view := (seed+phase)*rng.GoldenGamma%uint64(v.StarTwinklePhases) < uint64(v.StarTwinkleShown)
				beat := clock.BeatAtMS(ms)
				today := outside.TodaysTwinkle(x, y, beat)
				if view != today {
					t.Fatalf("the star at (%d, %d) at %d ms: the view has it shine %t, today %t", x, y, ms, view, today)
				}
				if got := outside.StarTwinkle(x, y, beat); got != today {
					t.Fatalf("the star at (%d, %d) at %d ms: the painter has it shine %t, today %t", x, y, ms, got, today)
				}
			}
		}
	}
}
