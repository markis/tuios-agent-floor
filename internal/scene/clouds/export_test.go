package clouds

import "tuios-agent-floor/internal/scene/pix"

// Today's clouds, as the code held them before the theme's view did: the
// office's city-sky holds each value, and a sky holds them but for the glow it
// gives up with no city (clouds.rs:55, 412, 525-593, 631-641).
const (
	CityGlowStep float32 = 0.16
	GlowNight    float32 = 0.5
	GlowGrain    float32 = 9.0
	GlowShare    float32 = 0.5
)

// Today's fixed colors of the clouds: the lit, body and shade tones of the
// day's, the sunset's and the night's light, and the city's glow; and how far a
// far, a mid and a near cloud leaned to the sky behind it.
var (
	CloudTones = [3][3]pix.RGB{
		{{R: 255, G: 251, B: 242}, {R: 231, G: 235, B: 243}, {R: 176, G: 189, B: 214}},
		{{R: 255, G: 194, B: 146}, {R: 222, G: 168, B: 168}, {R: 122, G: 100, B: 146}},
		{{R: 178, G: 188, B: 214}, {R: 66, G: 74, B: 98}, {R: 34, G: 38, B: 56}},
	}
	CityGlow    = pix.RGB{R: 104, G: 74, B: 62}
	CloudSkyMix = [3]float32{0.55, 0.25, 0}
)
