package sky

import (
	"math"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
)

// Fade is a value carried from From to To by a dither: To takes Share of the
// pixels (0..1, the weather's cloud share), From the rest. The dither that draws
// it belongs to the painter; here is only what it is built from.
type Fade[T any] struct {
	From, To T
	Share    float32
}

// Wash is a tint blended over a picture at Strength.
type Wash struct {
	Tint     pix.RGB
	Strength float32
}

// Veil is a weather's veil over the window glass: Color at Alpha, or no veil
// where the city shows crisp (Veiled false).
type Veil struct {
	Color  pix.RGB
	Alpha  float32
	Veiled bool
}

// Tones is one frame's sky, resolved against the theme: ResolveTones once per
// frame, every field a frame-wide answer.
type Tones struct {
	// GlassHorizon is the window sky near the horizon.
	GlassHorizon pix.RGB
	// GlassZenith is the window sky near the top of the pane.
	GlassZenith pix.RGB
	// Darkness is 1 - exterior: the darkness the artificial lights fight.
	Darkness float32
	// Sunlight is the sun's light reaching the interior, 0..1; none under the moon.
	Sunlight float32
	// SpillSlant is the window spill's lean going down, as a slope: columns per row.
	SpillSlant float32
	// GroundWash is the ground's night dim then its daylight lift, applied in order.
	GroundWash [2]Wash
	// ObjectWash is the cast this sky puts on a LIT OBJECT: the cool night term
	// then the warm day one, applied in order like the ground's two washes.
	ObjectWash [2]Wash
	// GroundTint is the weather's cast on the ground.
	GroundTint Fade[pix.RGB]
	// GlassVeil is the weather's veil over the window glass, lit for this frame.
	GlassVeil Fade[Veil]
	// GoldenHour is how strongly the golden hour blazes in the sky around the
	// city, 0..1.
	GoldenHour float32
	// StarStrength is how brightly the star field shows, 0..1; zero wherever it
	// would be too faint to read.
	StarStrength float32
}

// Moment is the moment a frame shows, to either painter: the sky at Timing.Now
// and its Tones, seen from Altitude.
type Moment struct {
	Sky Sky
	// Tones are always Sky's, resolved against the frame's theme.
	Tones    Tones
	Altitude float32
	// Timing is the wall clock for what tells the time (the sky's hour, the clock
	// face), and the beat every ambient loop reads instead.
	Timing clock.Timing
}

// Resolve is s, looked at under th from altitude on t. The sky is given, not
// derived from t, so a forced weather or flash carries.
func Resolve(s Sky, th *theme.Theme, altitude float32, t clock.Timing) Moment {
	return Moment{Sky: s, Tones: ResolveTones(s, th), Altitude: altitude, Timing: t}
}

const (
	// spillSlantMax is the steepest the window spill leans, at the low-sun extremes.
	spillSlantMax float32 = 0.7
	// nightGroundDim is how far a fully dark hour dims the interior.
	nightGroundDim float32 = 0.45
	// daylightGroundLift is how far a fully lit hour lifts the interior.
	daylightGroundLift float32 = 0.22
	// objectWashShare is below the ground's own share: a sprite carries art
	// contrast a full-strength wash would swallow.
	objectWashShare float32 = 0.55
	// starMin is the strength below which the star field is too faint to read, so
	// none shows; above it the stars ramp in from nothing.
	starMin float32 = 0.15
	// nightVeilMin is the least of a veil's own color veilLum brings up: the
	// city-light scatter that keeps fog reading as fog after dark.
	nightVeilMin float32 = 0.35
	// horizonAt is how far down the glass, as a share of it, the sky reaches its
	// horizon color from its zenith's.
	horizonAt float32 = 0.7
)

// sunTint is pale warm midday sunlight, the same under every theme.
var sunTint = pix.RGB{R: 255, G: 246, B: 224}

// ResolveTones is the tones sky takes under th.
func ResolveTones(s Sky, th *theme.Theme) Tones {
	light := s.Light()
	interior, exterior := light.Interior, light.Exterior
	body := s.Body()

	l := &th.Lighting
	warm := max(0, min(1, float32(body.Warmth*interior)))
	glassHorizon := l.NightSkyA.Mix(l.DaySkyA, exterior).Mix(l.TwilightA, float32(warm*0.5))
	glassZenith := l.NightSkyB.Mix(l.DaySkyB, exterior).Mix(l.TwilightB, float32(warm*0.5))

	// Leans away from the disc, which the painters place off this same azimuth.
	var sunlight, spillSlant float32
	if body.Kind == Sun {
		sunlight = interior
		spillSlant = float32(float32((0.5-body.Azimuth)*2.0) * spillSlantMax)
	}

	darkness := 1.0 - exterior
	groundWash := [2]Wash{
		{l.NightTint, float32(darkness * nightGroundDim)},
		{sunTint, float32(sunlight * daylightGroundLift)},
	}
	// SUPERPOSED, never chosen between: the ground runs both washes every frame,
	// so switching arms would step every object that crossed it while the ground
	// slid smoothly under them.
	objectWash := [2]Wash{
		{l.NightTint, float32(float32(darkness*nightGroundDim) * objectWashShare)},
		{sunTint, float32(float32(sunlight*daylightGroundLift) * objectWashShare)},
	}

	weather := s.Weather()
	veil := veilLum(body)
	stars := nightStarStrength(s, darkness)

	return Tones{
		GlassHorizon: glassHorizon,
		GlassZenith:  glassZenith,
		Darkness:     darkness,
		Sunlight:     sunlight,
		SpillSlant:   spillSlant,
		GroundWash:   groundWash,
		ObjectWash:   objectWash,
		GroundTint:   groundTintFade(weather),
		GlassVeil:    veilFade(weather, veil),
		GoldenHour:   GoldenHour(s),
		StarStrength: max(0, (stars-starMin)/(1.0-starMin)),
	}
}

// GroundTintShare is how far the weather's cast pulls the ground toward
// Tones.GroundTint's color.
const GroundTintShare float32 = 0.15

// groundTintFade is the weather's ground tint under weather: the incoming
// weather's on the clouds' share of the pixels.
func groundTintFade(weather WeatherMix) Fade[pix.RGB] {
	ends := weather.Ends()
	return Fade[pix.RGB]{
		From:  weatherGroundTint(ends[0]),
		To:    weatherGroundTint(ends[1]),
		Share: weather.Incoming(Cloud),
	}
}

func veilFade(weather WeatherMix, veil float32) Fade[Veil] {
	lit := func(w Weather) Veil {
		color, alpha, ok := glassVeil(w)
		if !ok {
			return Veil{}
		}
		return Veil{Color: litColor(color, veil), Alpha: alpha, Veiled: true}
	}
	ends := weather.Ends()
	return Fade[Veil]{From: lit(ends[0]), To: lit(ends[1]), Share: weather.Incoming(Cloud)}
}

// litColor is color at lum of its own brightness, its hue kept.
func litColor(c pix.RGB, lum float32) pix.RGB {
	scale := func(c uint8) uint8 { return uint8(math.Round(float64(float32(c) * lum))) }
	return pix.RGB{R: scale(c.R), G: scale(c.G), B: scale(c.B)}
}

// weatherGroundTint is the cast the weather lends the ground.
func weatherGroundTint(w Weather) pix.RGB {
	switch w {
	case Clear:
		return pix.RGB{R: 255, G: 252, B: 240}
	case Rain:
		return pix.RGB{R: 190, G: 200, B: 220}
	case Storm:
		return pix.RGB{R: 140, G: 145, B: 165}
	case Snow:
		return pix.RGB{R: 220, G: 230, B: 250}
	case Fog:
		// A luminous white-out: brighter than overcast's, not darker, or it reads
		// as dark mist.
		return pix.RGB{R: 228, G: 229, B: 233}
	case Overcast:
		return pix.RGB{R: 210, G: 210, B: 215}
	case Windy:
		return pix.RGB{R: 248, G: 248, B: 245}
	case Smog:
	}
	return pix.RGB{R: 215, G: 200, B: 165}
}

// glassVeil is the veil a weather lays over the window glass, as a color and
// alpha before veilLum lights it, or false where the city shows crisp.
func glassVeil(w Weather) (pix.RGB, float32, bool) {
	switch w {
	case Fog:
		return pix.RGB{R: 201, G: 204, B: 211}, 0.6625, true
	case Storm:
		return pix.RGB{R: 120, G: 126, B: 142}, 0.38, true
	case Rain:
		return pix.RGB{R: 168, G: 178, B: 198}, 0.20, true
	case Smog:
		return pix.RGB{R: 170, G: 153, B: 110}, 0.454, true
	case Overcast:
		return pix.RGB{R: 131, G: 135, B: 141}, 0.296, true
	case Clear, Snow, Windy:
	}
	return pix.RGB{}, 0, false
}

// veilLum is how much of a weather VEIL's own color the frame's sky brings up
// (0..1). The day term is the sky body's OWN luminance, deliberately NOT the
// transmission or the darkness: those already carry the weather (the veil color
// does too), and folding them in would darken a stormy noon twice.
func veilLum(b Body) float32 {
	return nightVeilMin + float32((1.0-nightVeilMin)*max(0, min(1, b.Lum)))
}

// GoldenHour is how strongly the golden hour blazes in the sky around the city,
// whatever the theme. SUN only: a low moon must never paint an orange cast,
// however warm and lit it computes, so the gate is absolute.
func GoldenHour(s Sky) float32 {
	return goldenHourBlaze(s.Body(), s.Transmission())
}

func goldenHourBlaze(b Body, a Transmission) float32 {
	if b.Kind != Sun {
		return 0
	}
	return max(0, min(1, float32(float32(b.Warmth*b.Lum)*a.Disc)))
}

// nightStarStrength is how brightly the star field would show this frame, before
// starMin's ramp. Stars ride nightfall, not darkness alone: the dawn and dusk sky
// is dark enough to pass a darkness gate, yet washes stars out.
func nightStarStrength(s Sky, darkness float32) float32 {
	return max(0, min(1, float32(float32(darkness*s.Transmission().Disc)*s.Nightfall())))
}

// HorizonShare is how far from its zenith color toward its horizon's the sky is gy
// rows down a glass glassH tall, 0..1.
func HorizonShare(gy float32, glassH uint16) float32 {
	return min(gy/float32(float32(glassH)*horizonAt), 1.0)
}
