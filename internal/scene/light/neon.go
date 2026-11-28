package light

import (
	"math"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/world"
)

// NeonLevels is the neon sign's light for one frame, theme-free: how lit and
// how alarmed the sign is. The painter maps it to colors.
type NeonLevels struct {
	// Alert is 0 for the brand hue, 1 for the "someone needs you" hue.
	Alert float32
	// Power is how hard the tube is driven, 0..1.
	Power float32
}

// The sign's moods, today's, which room picks the sign's levels among. The
// lights read none of them: a halo is thrown by the theme's sign (world.Neon).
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

// tau is a whole turn, in radians.
const tau float32 = 2 * math.Pi

// neonBreath is a 0..1 sine breath with trough floor, periodMS long. The ms
// reduce by INTEGER modulo before any float cast: at wall-clock magnitude an f32
// of the raw ms cannot tell two frames apart.
func neonBreath(elapsedMS uint64, periodMS int, floor float32) float32 {
	period := uint64(periodMS) //nolint:gosec // a theme's breath is 1 to 600000 ms (world)
	phase := float32(elapsedMS%period) / float32(period)
	wave := float32(sin32(float32(tau*phase))*0.5) + 0.5
	return floor + float32((1-floor)*wave)
}

// neonHaloStrength is the halo n throws at its tube, lit at l: breathing, the
// brand breath slow and the alert one faster and deeper (urgency without a
// strobe), dimmed by daylight down to n's share at noon, and none from a tube
// driven no harder than it is starved.
func neonHaloStrength(n *world.Neon, l NeonLevels, beat clock.Beat, darkness float32) float32 {
	ms := beat.MS()
	brand := n.HaloBrand * neonBreath(ms, n.BreathMS, n.BreathFloor)
	alert := n.HaloAlert * neonBreath(ms, n.AlertBreathMS, n.AlertBreathFloor)
	daylight := n.DaylightMin + float32((1-n.DaylightMin)*min(max(darkness, 0), 1))
	// A tube only throws light ABOVE its starved level: one darker than the wall
	// it hangs on has none to give.
	starved := n.Vacant.Power
	throw := max((l.Power-starved)/(1-starved), 0)
	return float32(throw*(brand+float32((alert-brand)*l.Alert))) * daylight
}

func sin32(x float32) float32 { return float32(math.Sin(float64(x))) }
