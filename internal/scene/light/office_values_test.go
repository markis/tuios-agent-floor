package light_test

import (
	"testing"

	"tuios-agent-floor/internal/scene/light"
	"tuios-agent-floor/internal/scene/world"
)

// The office theme's parts hold today's values of the lights: the lamps, the
// monitor halos, the spill, the dither and the contact shadows, and the neon's
// halo and moods.
func TestTheOfficeThemeHoldsTodaysValues(t *testing.T) {
	w, err := world.Load("office")
	if err != nil {
		t.Fatal(err)
	}
	l, n := w.Parts.Light.Falloff, w.Parts.Sign.Neon
	for _, c := range []struct {
		name      string
		got, want any
	}{
		{"light floor_lamp_radius", l.FloorLampRadius, light.FloorLampRadius},
		{"light desk_lamp_radius", l.DeskLampRadius, light.DeskLampRadius},
		{"light floor_lamp_gain", l.FloorLampGain, light.FloorLampGain},
		{"light desk_lamp_max", l.DeskLampMax, light.DeskLampMax},
		{"light screen_idle_max", l.ScreenIdleMax, light.ScreenIdleMax},
		{"light monitor_halo_intensity", l.MonitorHaloIntensity, light.MonitorHaloIntensity},
		{"light monitor_halo_w", l.MonitorHaloW, light.MonitorHaloW},
		{"light monitor_halo_h", l.MonitorHaloH, light.MonitorHaloH},
		{"light monitor_halo_share", l.MonitorHaloShare, light.MonitorHaloShare},
		{"light spill_sill", l.SpillSill, light.SpillSill},
		{"light spill_depth", l.SpillDepth, light.SpillDepth},
		{"light spill_max_widen", l.SpillMaxWiden, light.SpillMaxWiden},
		{"light bayer", l.Bayer, light.Bayer4x4},
		{"light falloff_tones", l.FalloffTones, light.FalloffTones},
		{"light seam", l.Seam, light.Seam},
		{"light noon_shadow", l.NoonShadow, light.NoonShadow},
		{"light night_shadow_loss", l.NightShadowLoss, light.NightShadowLoss},
		{"light contact_reach", l.ContactReach, light.ContactReach},
		{"light contact_flatten", l.ContactFlatten, light.ContactFlatten},
		{"light contact_half_h_min", l.ContactHalfHMin, light.ContactHalfHMin},
		{"light contact_half_h_max", l.ContactHalfHMax, light.ContactHalfHMax},
		{"sign halo_radius", n.HaloRadius, light.NeonHaloRadius},
		{"sign halo_brand", n.HaloBrand, light.NeonHaloBrand},
		{"sign halo_alert", n.HaloAlert, light.NeonHaloAlert},
		{"sign breath_ms", n.BreathMS, light.NeonBreathMS},
		{"sign breath_floor", n.BreathFloor, light.NeonBreathFloor},
		{"sign alert_breath_ms", n.AlertBreathMS, light.NeonAlertBreathMS},
		{"sign alert_breath_floor", n.AlertBreathFloor, light.NeonAlertBreathFloor},
		{"sign daylight_min", n.DaylightMin, light.NeonDaylightMin},
	} {
		if c.got != c.want {
			t.Errorf("%s is %v, want %v", c.name, c.got, c.want)
		}
	}
	for _, c := range []struct {
		name string
		got  world.NeonLevels
		want light.NeonLevels
	}{
		{"alert", n.Alert, light.NeonAlert},
		{"running", n.Running, light.NeonRunning},
		{"calm", n.Calm, light.NeonCalm},
		{"vacant", n.Vacant, light.NeonVacant},
		{"flash", n.Flash, light.NeonFlash},
	} {
		if c.got.Alert != c.want.Alert || c.got.Power != c.want.Power {
			t.Errorf("the sign's %s is %+v, want %+v", c.name, c.got, c.want)
		}
	}
}
