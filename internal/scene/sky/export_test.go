package sky

import "tuios-office/internal/scene/pix"

// What the external tests ask of the sky's own values: the office theme's
// parts must hold each of them.
const (
	SpillSlantMax      = spillSlantMax
	NightGroundDim     = nightGroundDim
	DaylightGroundLift = daylightGroundLift
	ObjectWashShare    = objectWashShare
	StarMin            = starMin
	HorizonAt          = horizonAt
)

// SunTint is sunTint.
var SunTint = sunTint

// WeatherGroundTint is weatherGroundTint.
func WeatherGroundTint(w Weather) pix.RGB { return weatherGroundTint(w) }
