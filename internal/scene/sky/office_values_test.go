package sky_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's parts hold the sky's own values: the washes, the sun's
// tint, the horizon, the twilight's pull, the weather's ground tints, and the
// spill's slant.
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
		{"view sun_tint", v.SunTint, sky.SunTint},
		{"view horizon_at", v.HorizonAt, sky.HorizonAt},
		{"view night_ground_dim", v.NightGroundDim, sky.NightGroundDim},
		{"view daylight_ground_lift", v.DaylightGroundLift, sky.DaylightGroundLift},
		{"view object_wash_share", v.ObjectWashShare, sky.ObjectWashShare},
		{"view star_min", v.StarMin, sky.StarMin},
		{"view twilight_share", v.TwilightShare, sky.TwilightShare},
		{"view ground_tint_share", v.GroundTintShare, sky.GroundTintShare},
		{"light spill_slant_max", w.Parts.Light.Falloff.SpillSlantMax, sky.SpillSlantMax},
	} {
		if c.got != c.want {
			t.Errorf("%s is %v, want %v", c.name, c.got, c.want)
		}
	}
	gt := &v.GroundTints
	tints := map[sky.Weather]pix.RGB{
		sky.Clear: gt.Clear, sky.Rain: gt.Rain, sky.Storm: gt.Storm, sky.Snow: gt.Snow,
		sky.Fog: gt.Fog, sky.Overcast: gt.Overcast, sky.Windy: gt.Windy, sky.Smog: gt.Smog,
	}
	for _, weather := range sky.AllWeathers {
		got, ok := tints[weather]
		if want := sky.TodaysGroundTint(weather); !ok || got != want {
			t.Errorf("the ground tint under %v is %v, want %v", weather, got, want)
		}
	}
	if len(tints) != len(sky.AllWeathers) {
		t.Errorf("the view tints %d weathers, the sky has %d", len(tints), len(sky.AllWeathers))
	}
}
