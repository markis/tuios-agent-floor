package room

import "time"

// Today's values of the floor's light, as the constants they were before the
// office theme's parts held them: TestTheOfficeThemeHoldsTodaysValues holds the
// parts to them. Nothing but the tests reads them; a floor reads its theme's.
const (
	FadeMS    = 1_600
	StutterMS = 5_000
	MinLevel  = float32(0.10)
	Debounce  = 5000 * time.Millisecond
	EaseTauMS = float32(800)
)

// StutterFlashesMS is the flash windows of a starved tube's stutter.
var StutterFlashesMS = [...][2]uint64{{1_875, 2_000}, {2_125, 2_250}, {2_375, 2_500}, {4_125, 4_250}}
