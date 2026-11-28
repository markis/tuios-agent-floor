package outside

import "tuios-office/internal/scene/clock"

// What the external tests ask of the window view's own values: the office
// theme's view must hold each of them.
const (
	SkyBands           = skyBands
	BlazeMin           = blazeMin
	BlazeShare         = blazeShare
	StarSparsity       = starSparsity
	StarAlphaMax       = starAlphaMax
	StarCycleBaseBeats = starCycleBaseBeats
	StarCycleSpanBeats = starCycleSpanBeats
	DiscRadius         = discRadius
	GlowRadius         = glowRadius
	GlowAlpha          = glowAlpha
	HorizonFrac        = horizonFrac
	ArcRiseFrac        = arcRiseFrac
	MinDiscVis         = minDiscVis
	HorizonFade        = horizonFade
)

// The view's fixed colors.
var (
	Blaze, BlazeLean = blaze, blazeLean
	StarColor        = starColor
	MoonShadow       = moonShadow
)

// StarTwinkle is starTwinkle.
func StarTwinkle(x, y int, b clock.Beat) bool { return starTwinkle(x, y, b) }

// StarSeed is starSeed.
func StarSeed(x, y int) uint64 { return starSeed(x, y) }
