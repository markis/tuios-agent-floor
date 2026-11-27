package skyline

import (
	"math"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
)

// skyline.rs:134-150.
const (
	// litDayPct is the percent of windows lit at noon: some offices keep their
	// lights on by day.
	litDayPct uint32 = 4
	// litDayGlow is how strongly a lit window glows at noon, where daylight washes
	// it out.
	litDayGlow float32 = 0.25
	// darkGlassTone is how far a dark window's glass sits from the theme's dark
	// window toward its building's tone.
	darkGlassTone float32 = 0.5
	// perMille is the resolution a window's place in the lit order is drawn at.
	perMille uint32 = 1000
	// blinkOffIn is one lit window in this many that stays dark: at the rest beat
	// the blink's turn is always the first.
	blinkOffIn uint32 = 12
)

// beaconRed is an aviation obstruction light's red, the same under every theme
// (skyline.rs:150).
var beaconRed = pix.RGB{R: 255, G: 36, B: 28}

// litBelow is the place in the lit order, per mille, below which a window of p
// burns under darkness: the share of lit windows rises from litDayPct at noon to
// the plane's own by night (skyline.rs:351-353).
func litBelow(p Plane, darkness float32) float32 {
	d := &depths[p]
	night := float32(d.litNightPct - min(litDayPct, d.litNightPct))
	share := float32(litDayPct) + float32(night*min(max(darkness, 0), 1))
	return share * float32(perMille/100)
}

// litThreshold is the whole number of places litBelow lets burn: two darknesses
// with one threshold light the same windows.
func litThreshold(p Plane, darkness float32) int {
	return int(math.Ceil(float64(litBelow(p, darkness))))
}

// lit is whether window index of a stand of p hashed hash burns under darkness,
// and if so a seed for which of the theme's lit hues it burns in. Each window
// keeps its place in the lit order, so lights come on one by one as it darkens;
// at the rest beat a fixed few stay dark (skyline.rs:342, turn 0).
func lit(p Plane, hash uint32, index int, darkness float32) (uint32, bool) {
	r := hash32(hash ^ depths[p].salt ^ uint32(index)*0x2545_F491) //nolint:gosec // a hash, which wraps
	if float32(r%perMille) >= litBelow(p, darkness) {
		return 0, false
	}
	if hash32(r)%blinkOffIn == 0 {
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

// colorsOf is p's colors: the hour's building tone lifted by the plane's depth
// and hazed toward the horizon (skyline.rs:383).
func colorsOf(p Plane, tones *sky.Tones, th *theme.Theme) planeColors {
	d := &depths[p]
	o := &th.Office
	haze := func(c pix.RGB) pix.RGB { return c.Mix(tones.GlassHorizon, d.haze) }
	tone := o.BuildingLight.Mix(o.BuildingDark, tones.Darkness).Ramp(d.lift)
	glass := o.CityDarkWindow.Mix(tone, darkGlassTone)
	glow := max(tones.Darkness, litDayGlow)
	c := planeColors{
		facade:  haze(tone),
		shade:   haze(tone.Ramp(-1)),
		roof:    haze(tone.Ramp(1)),
		glass:   haze(glass),
		mullion: haze(tone.Ramp(-2)),
		detail:  haze(tone.Ramp(-1)),
		sign:    haze(tone.Mix(th.Lighting.TwilightA, tones.Darkness)),
		beacon:  haze(glass.Mix(beaconRed, glow)),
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
