package skyline

import (
	"math"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// perMille is the resolution a window's place in the lit order is drawn at
// (skyline.rs:134-150).
const perMille uint32 = 1000

// litBelow is the place in the lit order, per mille, below which a window of p
// burns under darkness in the view v: the share of lit windows rises from the
// view's LitDayPct at noon (some offices keep their lights on by day) to the
// plane's own LitNightPct by night (skyline.rs:351-353).
func litBelow(v *world.CitySky, p Plane, darkness float32) float32 {
	d := depthOf(v, p)
	night := float32(d.LitNightPct - min(v.LitDayPct, d.LitNightPct))
	share := float32(v.LitDayPct) + float32(night*min(max(darkness, 0), 1))
	return share * float32(perMille/100)
}

// litThreshold is the whole number of places litBelow lets burn: two darknesses
// with one threshold light the same windows.
func litThreshold(v *world.CitySky, p Plane, darkness float32) int {
	return int(math.Ceil(float64(litBelow(v, p, darkness))))
}

// lit is whether window index of a stand of p hashed hash burns under darkness
// in the view v, and if so a seed for which of the theme's lit hues it burns
// in. Each window keeps its place in the lit order, so lights come on one by
// one as it darkens; at the rest beat one lit window in the view's BlinkOffIn
// stays dark, the blink's turn always the first (skyline.rs:342, turn 0).
func lit(v *world.CitySky, p Plane, hash uint32, index int, darkness float32) (uint32, bool) {
	r := hash32(hash ^ saltOf(v, p) ^ uint32(index)*0x2545_F491) //nolint:gosec // a hash, which wraps
	if float32(r%perMille) >= litBelow(v, p, darkness) {
		return 0, false
	}
	if hash32(r)%uint32(v.BlinkOffIn) == 0 { //nolint:gosec // a theme's blink is from 1 to 1024
		return 0, false
	}
	return r / perMille, true
}

// planeColors is a plane's color for each material under the hour's sky, its lit
// windows' hues and a tower light's (skyline.rs:367).
type planeColors struct {
	facade, shade, roof, glass, mullion, detail, sign pix.RGB
	lit                                               [3]pix.RGB
	beacon                                            pix.RGB
}

// colorsOf is p's colors in the view v: the hour's building tone lifted by the
// plane's depth and hazed toward the horizon, each material its stops from it
// (skyline.rs:383). A dark window's glass sits the view's DarkGlassTone from the
// theme's dark window toward the building's tone; a lit one, and a tower
// light's red, glow at least the view's LitDayGlow, where daylight washes them
// out.
func colorsOf(v *world.CitySky, p Plane, tones *sky.Tones, th *theme.Theme) planeColors {
	d, stops := depthOf(v, p), &v.MaterialStops
	o := &th.Office
	haze := func(c pix.RGB) pix.RGB { return c.Mix(tones.GlassHorizon, d.Haze) }
	tone := o.BuildingLight.Mix(o.BuildingDark, tones.Darkness).Ramp(d.Lift)
	glass := o.CityDarkWindow.Mix(tone, v.DarkGlassTone)
	glow := max(tones.Darkness, v.LitDayGlow)
	c := planeColors{
		facade:  haze(tone),
		shade:   haze(tone.Ramp(stops.Shade)),
		roof:    haze(tone.Ramp(stops.Roof)),
		glass:   haze(glass),
		mullion: haze(tone.Ramp(stops.Mullion)),
		detail:  haze(tone.Ramp(stops.Detail)),
		sign:    haze(tone.Mix(th.Lighting.TwilightA, tones.Darkness)),
		beacon:  haze(glass.Mix(v.BeaconRed, glow)),
	}
	for i, l := range o.CityLitWindows {
		c.lit[i] = haze(glass.Mix(l, glow))
	}
	return c
}

// material is the color m is drawn in.
func (c *planeColors) material(m art.Material) pix.RGB {
	switch m {
	case art.Facade:
		return c.facade
	case art.Shade:
		return c.shade
	case art.Roof:
		return c.roof
	case art.Glass:
		return c.glass
	case art.Mullion:
		return c.mullion
	case art.Detail:
		return c.detail
	case art.Sign:
		return c.sign
	}
	return c.facade
}

// window is a window's color: lit in its hue, or dark glass.
func (c *planeColors) window(seed uint32, on bool) pix.RGB {
	if !on {
		return c.glass
	}
	return c.lit[seed%uint32(len(c.lit))]
}
