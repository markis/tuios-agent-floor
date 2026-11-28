package light

// Today's values, which the lights' own constants held until the theme did: the
// office theme's parts must hold each of them (TestTheOfficeThemeHoldsTodaysValues).
const (
	FloorLampRadius              = 11
	DeskLampRadius               = 5
	FloorLampGain        float32 = 0.55
	DeskLampMax          float32 = 0.42
	ScreenIdleMax        float32 = 0.55
	MonitorHaloIntensity float32 = 0.8
	MonitorHaloW                 = 5
	MonitorHaloH                 = 2
	MonitorHaloShare     float32 = 0.4
	SpillSill            float32 = 0.32
	SpillDepth                   = 12
	SpillMaxWiden                = 3
	FalloffTones                 = 3
	Seam                 float32 = 0.3
	NoonShadow           float32 = 0.5
	NightShadowLoss      float32 = 0.3
	ContactReach                 = 1
	ContactFlatten               = 3
	ContactHalfHMin              = 2
	ContactHalfHMax              = 3
	NeonHaloRadius               = 7
	NeonHaloBrand        float32 = 0.44
	NeonHaloAlert        float32 = 0.58
	NeonBreathMS                 = 6_000
	NeonBreathFloor      float32 = 0.85
	NeonAlertBreathMS            = 3_000
	NeonAlertBreathFloor float32 = 0.62
	NeonDaylightMin      float32 = 0.5
)

// Today's sign moods, which room picked the sign's levels among until the
// theme's sign held them (world.Neon): the office theme's sign must hold each.
var (
	// NeonAlert is someone waiting on the user.
	NeonAlert = NeonLevels{Alert: 1, Power: 1}
	// NeonRunning is agents working, nobody waiting.
	NeonRunning = NeonLevels{Alert: 0, Power: 1}
	// NeonCalm is everyone present idle.
	NeonCalm = NeonLevels{Alert: 0, Power: 0.62}
	// NeonVacant is a vacant room: the tube barely holds, and stutters.
	NeonVacant = NeonLevels{Alert: 0, Power: 0.16}
	// NeonFlash is a stutter's flash: the starved tube catching for an instant.
	NeonFlash = NeonLevels{Alert: 0, Power: 0.9}
)

// Bayer4x4 is today's ordered dither's threshold matrix.
var Bayer4x4 = [4][4]uint8{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}
