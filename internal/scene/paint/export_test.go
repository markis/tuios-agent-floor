package paint

import (
	"time"

	"tuios-agent-floor/internal/scene/clock"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/theme"
	"tuios-agent-floor/internal/scene/world"
)

// Today's values of the painter, as the constants and fixed colors it held
// before the office theme's parts did: TestTheOfficeThemeHoldsTodaysValues holds
// the parts to them. Nothing but the tests reads them; the painter reads its
// theme's parts.
const (
	SpecklePeriod       = 17
	NeonTubeWhiten      = float32(0.38)
	NeonInteriorTint    = float32(0.07)
	MullionStride       = 10
	GlintAt             = 5
	GlintGap            = 2
	PaneLift            = 3
	RunnerLatticeStride = 10
	ScreenCasingTint    = 0.35
	ScreenUpperLift     = 0.4
	ScanlineLift        = 0.7
	SteamCycleMS        = 1800
	SteamPuffs          = 3
	SteamRowMS          = clock.FullTickMS
	SteamWiggleMS       = 2 * clock.FullTickMS

	// The clock's hands: the hour's past the dial's middle, and the minute's at a
	// cardinal and at a diagonal.
	HourReach, MinuteReach, DiagonalMinuteReach = 1, 2, 1

	// The keys the desk props draw their cup's body and shadow, and the token
	// tower and its sheet their paper, in.
	CupKey, CupShadeKey, PaperKey, PaperShadeKey = 'V', '%', '¤', '!'
)

// The painter's fixed colors, the clock's dial and the appliances' keys.
var (
	White, Black                        = pix.RGB{R: 255, G: 255, B: 255}, pix.RGB{}
	RimLift, PostLift                   = [3]uint8{125, 135, 124}, [3]uint8{18, 52, 86}
	BinOuter, BinRim, BagLiner, BagFill = pix.RGB{R: 70, G: 70, B: 78}, pix.RGB{R: 100, G: 100, B: 108},
		pix.RGB{R: 200, G: 200, B: 210}, pix.RGB{R: 160, G: 160, B: 170}
	MeetingFabric, MeetingFabricLit = pix.RGB{R: 0x4f, G: 0x6d, B: 0x77}, pix.RGB{R: 0x6a, G: 0x8e, B: 0x98}
	CoolerWater                     = pix.RGB{R: 100, G: 180, B: 230}
	ClockDial                       = []string{
		"..RRR..",
		".RFFFR.",
		"RFFFFFR",
		"RFFFFFR",
		"RFFFFFR",
		".RFFFR.",
		"..RRR..",
	}
	ApplianceKeys = world.ApplianceKeys{
		VendingBody: 'Б', VendingPanel: 'П', VendingDrinks: [4]rune{'Ч', 'Ш', 'Щ', 'Э'}, VendingTrim: 'Ф', VendingDark: 'Ы',
		PrinterBody: 'Ю', PrinterTop: 'Я', PrinterGlass: 'Ё', PrinterPaper: 'Й', PrinterTray: 'Ц',
	}
)

// CarpetTone is the tone a carpet speckled as s lays at (x, y): 0 its light
// speckle, 1 its base, 2 its dark speckle.
func CarpetTone(s *world.Speckle, x, y int) int {
	th := &theme.Theme{}
	th.Surface.CarpetLight, th.Surface.CarpetBase, th.Surface.CarpetDark = pix.RGB{R: 250}, pix.RGB{G: 250}, pix.RGB{B: 250}
	tones, share := &sky.Tones{}, float32(0.15)
	switch carpetOf(s, share, tones, th).at(x, y) {
	case th.Surface.CarpetLight.Mix(tones.GroundTint, share):
		return 0
	case th.Surface.CarpetDark.Mix(tones.GroundTint, share):
		return 2
	}
	return 1
}

// PaintClock is paintClock.
func PaintClock(buf *pix.Buffer, at layout.Point, now time.Time, th *theme.Theme, d *world.Dial) {
	paintClock(buf, at, now, th, d)
}
