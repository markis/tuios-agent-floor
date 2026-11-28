package skyline

// What the external tests ask of the city's own values: the office theme's view
// must hold each of them.
const (
	LitDayPct     = litDayPct
	LitDayGlow    = litDayGlow
	DarkGlassTone = darkGlassTone
	BlinkOffIn    = blinkOffIn
	BeaconIn      = beaconIn
	WestJitter    = westJitter
)

// The city's fixed color and its plain blocks.
var (
	BeaconRed         = beaconRed
	BlockW, BlockHPct = blockW, blockHPct
)

// Depth is a plane's depth, its fields exported.
type Depth struct {
	Salt                 uint32
	Lift                 int
	Haze                 float32
	LitNightPct          uint32
	BandPct, AltitudePct int
	Gap                  [2]int
}

// DepthOf is p's depth.
func DepthOf(p Plane) Depth {
	d := depths[p]
	return Depth{
		Salt: d.salt, Lift: d.lift, Haze: d.haze, LitNightPct: d.litNightPct,
		BandPct: d.bandPct, AltitudePct: d.altitudePct, Gap: d.gap,
	}
}
