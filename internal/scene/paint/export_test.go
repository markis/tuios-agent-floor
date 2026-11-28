package paint

import (
	"time"

	"tuios-office/internal/scene/layout"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
)

// What the external tests ask of the painter's own values: the office theme's
// parts must hold each of them.
const (
	SpecklePeriod       = specklePeriod
	NeonTubeWhiten      = neonTubeWhiten
	NeonInteriorTint    = neonInteriorTint
	MullionStride       = mullionStride
	GlintAt             = glintAt
	GlintGap            = glintGap
	PaneLift            = paneLift
	RunnerLatticeStride = runnerLatticeStride
	ScreenCasingTint    = screenCasingTint
	ScreenUpperLift     = screenUpperLift
	ScanlineLift        = scanlineLift
	SteamCycleMS        = steamCycleMS
	SteamPuffs          = steamPuffs
	SteamRowMS          = steamRowMS
	SteamWiggleMS       = steamWiggleMS
)

// The painter's fixed colors, and the clock's dial.
var (
	White, Black                        = white, black
	RimLift, PostLift                   = rimLift, postLift
	BinOuter, BinRim, BagLiner, BagFill = binOuter, binRim, bagLiner, bagFill
	MeetingFabric, MeetingFabricLit     = meetingFabric, meetingFabricLit
	ClockDial                           = clockDial[:]
)

// CarpetTone is the tone the carpet lays at (x, y): 0 its light speckle, 1 its
// base, 2 its dark speckle.
func CarpetTone(x, y int) int {
	th := &theme.Theme{}
	th.Surface.CarpetLight, th.Surface.CarpetBase, th.Surface.CarpetDark = pix.RGB{R: 250}, pix.RGB{G: 250}, pix.RGB{B: 250}
	c := carpetOf(&sky.Tones{}, th)
	switch c.at(x, y) {
	case c.lit:
		return 0
	case c.dark:
		return 2
	}
	return 1
}

// PaintClock is paintClock.
func PaintClock(buf *pix.Buffer, at layout.Point, now time.Time, th *theme.Theme) {
	paintClock(buf, at, now, th)
}
