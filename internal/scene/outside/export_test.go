package outside

import (
	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/rng"
)

// Today's window view, as the code held it before the theme's view did: the
// office theme's view must hold each value (celestial.rs:46-66, 150-263).
const (
	SkyBands                   = 4
	BlazeMin           float32 = 0.05
	BlazeShare         float32 = 0.35
	StarSparsity               = 47
	StarAlphaMax       float32 = 0.55
	StarCycleBaseBeats         = 16
	StarCycleSpanBeats         = 24
	DiscRadius         float32 = 5
	GlowRadius         float32 = 3
	GlowAlpha          float32 = 0.55
	HorizonFrac        float32 = 0.55
	ArcRiseFrac        float32 = 0.80
	MinDiscVis         float32 = 0.08
	HorizonFade        float32 = 0.1
)

// Today's fixed colors of the view.
var (
	Blaze      = pix.RGB{R: 255, G: 160, B: 60}
	BlazeLean  = [3]float32{0.4, 0.25, 0.1}
	StarColor  = pix.RGB{R: 255, G: 255, B: 255}
	MoonShadow = pix.RGB{R: 30, G: 34, B: 52}
)

// TodaysTwinkle is whether the star at (x, y) shone on the beat b before the
// theme's view held its twinkle: seven phases in ten of a cycle of 16 to 39
// beats (celestial.rs:229-236).
func TodaysTwinkle(x, y int, b clock.Beat) bool {
	seed := starSeed(x, y)
	cycle := (StarCycleBaseBeats + seed%StarCycleSpanBeats) * clock.FullTickMS
	return (seed+b.MS()/cycle)*rng.GoldenGamma%10 < 7
}

// StarTwinkle is starTwinkle under the office theme's view.
func StarTwinkle(x, y int, b clock.Beat) bool { return starTwinkle(officeView().TheSky(), x, y, b) }

// StarSeed is starSeed.
func StarSeed(x, y int) uint64 { return starSeed(x, y) }
