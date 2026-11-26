package light

import (
	"math"

	"tuios-office/internal/scene/clock"
)

// NeonLevels is the neon sign's light for one frame, theme-free: how lit and
// how alarmed the sign is. The painter maps it to colors.
type NeonLevels struct {
	// Alert is 0 for the brand hue, 1 for the "someone needs you" hue.
	Alert float32
	// Power is how hard the tube is driven, 0..1.
	Power float32
}

// The sign's moods.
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

const (
	neonHaloBrand float32 = 0.44
	neonHaloAlert float32 = 0.58
	// neonBreathMS and its floor are the slow brand breath: the alert breath is
	// faster and deeper, urgency without a strobe.
	neonBreathMS         = 6_000
	neonBreathFloor      = float32(0.85)
	neonAlertBreathMS    = 3_000
	neonAlertBreathFloor = float32(0.62)
	// neonDaylightMin is the share of its halo daylight leaves a neon at noon;
	// at night it keeps all of it.
	neonDaylightMin float32 = 0.5

	tau float32 = 2 * math.Pi
)

// neonBreath is a 0..1 sine breath with trough floor. The ms reduce by INTEGER
// modulo before any float cast: at wall-clock magnitude an f32 of the raw ms
// cannot tell two frames apart.
func neonBreath(elapsedMS, periodMS uint64, floor float32) float32 {
	phase := float32(elapsedMS%periodMS) / float32(periodMS)
	wave := float32(sin32(float32(tau*phase))*0.5) + 0.5
	return floor + float32((1-floor)*wave)
}

// neonHaloStrength is the neon halo's strength at the tube: breathing, dimmed by
// daylight, and none from a tube driven no harder than it is starved.
func neonHaloStrength(l NeonLevels, beat clock.Beat, darkness float32) float32 {
	ms := beat.MS()
	brand := neonHaloBrand * neonBreath(ms, neonBreathMS, neonBreathFloor)
	alert := neonHaloAlert * neonBreath(ms, neonAlertBreathMS, neonAlertBreathFloor)
	daylight := neonDaylightMin + float32((1-neonDaylightMin)*min(max(darkness, 0), 1))
	// A tube only throws light ABOVE its starved level: one darker than the wall
	// it hangs on has none to give.
	starved := NeonVacant.Power
	throw := max((l.Power-starved)/(1-starved), 0)
	return float32(throw*(brand+float32((alert-brand)*l.Alert))) * daylight
}

func sin32(x float32) float32 { return float32(math.Sin(float64(x))) }
