package skyline

import "tuios-agent-floor/internal/scene/pix"

// Today's city, as the code held it before the theme's view did: the office
// theme's view must hold each value (skyline.rs:97-165).
const (
	LitDayPct     uint32  = 4
	LitDayGlow    float32 = 0.25
	DarkGlassTone float32 = 0.5
	BlinkOffIn    uint32  = 12
	BeaconIn      uint32  = 2
	WestJitter    uint32  = 4
)

// Today's fixed color of the city, and its plain blocks.
var (
	BeaconRed = pix.RGB{R: 255, G: 36, B: 28}
	BlockW    = [2]int{2, 5}
	BlockHPct = [2]int{40, 100}
)

// MaterialStops is today's ramp stops of a building's materials from its
// facade, once literals in colorsOf.
var MaterialStops = struct{ Shade, Roof, Mullion, Detail int }{Shade: -1, Roof: 1, Mullion: -2, Detail: -1}

// Depth is a plane's depth as the code held it.
type Depth struct {
	Salt                 uint32
	Lift                 int
	Haze                 float32
	LitNightPct          uint32
	BandPct, AltitudePct int
	Gap                  [2]int
}

// DepthOf is today's depth of p.
func DepthOf(p Plane) Depth {
	return [...]Depth{
		Far:  {Salt: 3, Lift: 2, Haze: 0.5, LitNightPct: 40, BandPct: 30, AltitudePct: 0, Gap: [2]int{0, 1}},
		Mid:  {Salt: 41, Lift: 1, Haze: 0.25, LitNightPct: 50, BandPct: 50, AltitudePct: 20, Gap: [2]int{0, 2}},
		Near: {Salt: 97, Lift: 0, Haze: 0, LitNightPct: 55, BandPct: 65, AltitudePct: 45, Gap: [2]int{2, 7}},
	}[p]
}
