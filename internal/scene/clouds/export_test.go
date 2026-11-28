package clouds

import "tuios-office/internal/scene/pix"

// What the external tests ask of the clouds' own values: the office theme's
// view must hold each of them.
const (
	CityGlowStep = cityGlowStep
	GlowNight    = glowNight
	GlowGrain    = glowGrain
	GlowShare    = glowShare
)

// The clouds' fixed colors: the lit, body and shade tones of the day's, the
// sunset's and the night's light, and the city's glow.
var (
	CloudTones = [3][3]pix.RGB{day.tones, sunset.tones, night.tones}
	CityGlow   = cityGlow
)
