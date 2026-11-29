package skyline_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/skyline"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's view holds the city's own values: each plane's depth, the
// lit windows' shares, the tower lights, the plain blocks and the materials'
// ramp stops.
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
		{"lit_day_pct", v.LitDayPct, int(skyline.LitDayPct)},
		{"lit_day_glow", v.LitDayGlow, skyline.LitDayGlow},
		{"dark_glass_tone", v.DarkGlassTone, skyline.DarkGlassTone},
		{"blink_off_in", v.BlinkOffIn, int(skyline.BlinkOffIn)},
		{"beacon_in", v.BeaconIn, int(skyline.BeaconIn)},
		{"west_jitter", v.WestJitter, int(skyline.WestJitter)},
		{"beacon_red", v.BeaconRed, skyline.BeaconRed},
		{"block_w", v.BlockW, skyline.BlockW},
		{"block_h_pct", v.BlockHPct, skyline.BlockHPct},
		{"material_stops.shade", v.MaterialStops.Shade, skyline.MaterialStops.Shade},
		{"material_stops.roof", v.MaterialStops.Roof, skyline.MaterialStops.Roof},
		{"material_stops.mullion", v.MaterialStops.Mullion, skyline.MaterialStops.Mullion},
		{"material_stops.detail", v.MaterialStops.Detail, skyline.MaterialStops.Detail},
	} {
		if c.got != c.want {
			t.Errorf("view %s is %v, want %v", c.name, c.got, c.want)
		}
	}
	if len(v.CityDepths) != len(skyline.Planes) {
		t.Fatalf("the view has %d city depths, the city %d planes", len(v.CityDepths), len(skyline.Planes))
	}
	for i, p := range skyline.Planes {
		d, want := v.CityDepths[i], skyline.DepthOf(p)
		got := skyline.Depth{
			Salt: uint32(d.Salt), Lift: d.Lift, Haze: d.Haze, LitNightPct: uint32(d.LitNightPct),
			BandPct: d.BandPct, AltitudePct: d.AltitudePct, Gap: d.Gap,
		}
		if got != want || d.Salt != int(want.Salt) || d.LitNightPct != int(want.LitNightPct) {
			t.Errorf("plane %d's depth is %+v, want %+v", p, d, want)
		}
	}
}
