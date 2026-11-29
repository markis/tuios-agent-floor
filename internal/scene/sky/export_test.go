package sky

import "tuios-agent-floor/internal/scene/pix"

// Today's sky, as the code held it before the theme's parts did: the office
// theme's parts must hold each value.
const (
	SpillSlantMax      float32 = 0.7
	NightGroundDim     float32 = 0.45
	DaylightGroundLift float32 = 0.22
	ObjectWashShare    float32 = 0.55
	StarMin            float32 = 0.15
	HorizonAt          float32 = 0.7
	// TwilightShare is how far a warm body pulled the glass toward twilight,
	// once a literal in ResolveTones.
	TwilightShare float32 = 0.5
	// GroundTintShare is how far the weather's cast pulled the ground toward
	// Tones.GroundTint's color.
	GroundTintShare float32 = 0.15
)

// SunTint is today's pale warm midday sunlight.
var SunTint = pix.RGB{R: 255, G: 246, B: 224}

// TodaysGroundTint is the cast the weather w lent the ground before the theme's
// view held it.
func TodaysGroundTint(w Weather) pix.RGB {
	return [...]pix.RGB{
		Clear:    {R: 255, G: 252, B: 240},
		Rain:     {R: 190, G: 200, B: 220},
		Storm:    {R: 140, G: 145, B: 165},
		Snow:     {R: 220, G: 230, B: 250},
		Fog:      {R: 228, G: 229, B: 233},
		Overcast: {R: 210, G: 210, B: 215},
		Windy:    {R: 248, G: 248, B: 245},
		Smog:     {R: 215, G: 200, B: 165},
	}[w]
}
