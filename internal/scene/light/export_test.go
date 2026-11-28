package light

// What the external tests ask of the lights' own values: the office theme's
// parts must hold each of them.
const (
	FloorLampGain        = floorLampGain
	DeskLampMax          = deskLampMax
	MonitorHaloIntensity = monitorHaloIntensity
	MonitorHaloW         = monitorHaloW
	MonitorHaloH         = monitorHaloH
	MonitorHaloShare     = monitorHaloShare
	SpillSill            = spillSill
	SpillMaxWiden        = spillMaxWiden
	NoonShadow           = noonShadow
	NightShadowLoss      = nightShadowLoss
	ContactReach         = contactReach
	ContactFlatten       = contactFlatten
	ContactHalfHMin      = contactHalfHMin
	ContactHalfHMax      = contactHalfHMax
	NeonHaloBrand        = neonHaloBrand
	NeonHaloAlert        = neonHaloAlert
	NeonBreathMS         = neonBreathMS
	NeonBreathFloor      = neonBreathFloor
	NeonAlertBreathMS    = neonAlertBreathMS
	NeonAlertBreathFloor = neonAlertBreathFloor
	NeonDaylightMin      = neonDaylightMin
)

// Bayer4x4 is the ordered dither's threshold matrix.
var Bayer4x4 = bayer4x4
