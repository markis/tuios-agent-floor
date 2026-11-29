package clouds_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/clouds"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's view holds the clouds' own values: their tones under the
// three lights, the city's glow on a night's shade, and how far each depth
// leans to the sky behind it.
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
		{"cloud_day", v.CloudDay, clouds.CloudTones[0]},
		{"cloud_sunset", v.CloudSunset, clouds.CloudTones[1]},
		{"cloud_night", v.CloudNight, clouds.CloudTones[2]},
		{"city_glow", v.CityGlow, clouds.CityGlow},
		{"city_glow_step", v.CityGlowStep, clouds.CityGlowStep},
		{"glow_night", v.GlowNight, clouds.GlowNight},
		{"glow_grain", v.GlowGrain, clouds.GlowGrain},
		{"glow_share", v.GlowShare, clouds.GlowShare},
		{"cloud_sky_mix", v.CloudSkyMix, clouds.CloudSkyMix},
	} {
		if c.got != c.want {
			t.Errorf("view %s is %v, want %v", c.name, c.got, c.want)
		}
	}
}

// A sky theme's view holds the clouds' tones and measures too, with no city's
// glow on their shade: there is no city before it to light them.
func TestASkyThemeHoldsTheCloudsValues(t *testing.T) {
	w, err := world.Load("study-room")
	if err != nil {
		t.Fatal(err)
	}
	v := w.Parts.View.TheSky()
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"cloud_day", v.CloudDay, clouds.CloudTones[0]},
		{"cloud_sunset", v.CloudSunset, clouds.CloudTones[1]},
		{"cloud_night", v.CloudNight, clouds.CloudTones[2]},
		{"city_glow", v.CityGlow, clouds.CityGlow},
		{"city_glow_step", v.CityGlowStep, clouds.CityGlowStep},
		{"glow_night", v.GlowNight, clouds.GlowNight},
		{"glow_grain", v.GlowGrain, clouds.GlowGrain},
		{"glow_share", v.GlowShare, float32(0)},
		{"cloud_sky_mix", v.CloudSkyMix, clouds.CloudSkyMix},
	} {
		if c.got != c.want {
			t.Errorf("view %s is %v, want %v", c.name, c.got, c.want)
		}
	}
}
