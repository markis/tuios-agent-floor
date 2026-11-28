package sky

import (
	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/theme"
	"tuios-office/internal/scene/world"
)

// Wash is a tint blended over a picture at Strength.
type Wash struct {
	Tint     pix.RGB
	Strength float32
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
	GroundTint pix.RGB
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
// derived from t, so a weather given to At carries. Its tones are the theme's:
// view is its view through the windows and lit its light, whose window spill
// leans with the sun (ResolveTones), the frame's theme's, for reading only.
func Resolve(s Sky, th *theme.Theme, view *world.View, lit *world.Light, altitude float32, t clock.Timing) Moment {
	return Moment{Sky: s, Tones: ResolveTones(s, th, view, lit), Altitude: altitude, Timing: t}
}

// ResolveTones is the tones sky takes under th, its view through the windows
// view and its light lit. The view gives the washes' shares, the sun's tint and
// the weather's cast; the light gives how far the window spill leans at most,
// at the low-sun extremes.
func ResolveTones(s Sky, th *theme.Theme, view *world.View, lit *world.Light) Tones {
	v := view.CitySky
	light := s.Light()
	interior, exterior := light.Interior, light.Exterior
	body := s.Body()

	l := &th.Lighting
	warm := max(0, min(1, float32(body.Warmth*interior)))
	glassHorizon := l.NightSkyA.Mix(l.DaySkyA, exterior).Mix(l.TwilightA, float32(warm*v.TwilightShare))
	glassZenith := l.NightSkyB.Mix(l.DaySkyB, exterior).Mix(l.TwilightB, float32(warm*v.TwilightShare))

	// Leans away from the disc, which the painters place off this same azimuth.
	var sunlight, spillSlant float32
	if body.Kind == Sun {
		sunlight = interior
		spillSlant = float32(float32((0.5-body.Azimuth)*2.0) * lit.Falloff.SpillSlantMax)
	}

	darkness := 1.0 - exterior
	groundWash := [2]Wash{
		{l.NightTint, float32(darkness * v.NightGroundDim)},
		{v.SunTint, float32(sunlight * v.DaylightGroundLift)},
	}
	// SUPERPOSED, never chosen between: the ground runs both washes every frame,
	// so switching arms would step every object that crossed it while the ground
	// slid smoothly under them. A lit object takes them at ObjectWashShare, below
	// the ground's own: a sprite carries art contrast a full-strength wash would
	// swallow.
	objectWash := [2]Wash{
		{l.NightTint, float32(float32(darkness*v.NightGroundDim) * v.ObjectWashShare)},
		{v.SunTint, float32(float32(sunlight*v.DaylightGroundLift) * v.ObjectWashShare)},
	}

	stars := nightStarStrength(s, darkness)

	return Tones{
		GlassHorizon: glassHorizon,
		GlassZenith:  glassZenith,
		Darkness:     darkness,
		Sunlight:     sunlight,
		SpillSlant:   spillSlant,
		GroundWash:   groundWash,
		ObjectWash:   objectWash,
		GroundTint:   weatherGroundTint(s.Weather(), &v.GroundTints),
		GoldenHour:   GoldenHour(s),
		// Below StarMin the star field is too faint to read, so none shows; above
		// it the stars ramp in from nothing.
		StarStrength: max(0, (stars-v.StarMin)/(1.0-v.StarMin)),
	}
}

// GroundTintShare is how far the weather's cast pulls the ground toward
// Tones.GroundTint's color. The theme's view holds it too
// (world.CitySky.GroundTintShare), and TestTheOfficeThemeHoldsTodaysValues
// holds the two equal; the painter reads this one until it reads the view's.
const GroundTintShare float32 = 0.15

// weatherGroundTint is the cast the weather w lends the ground, of tints.
func weatherGroundTint(w Weather, tints *world.GroundTints) pix.RGB {
	switch w {
	case Clear:
		return tints.Clear
	case Rain:
		return tints.Rain
	case Storm:
		return tints.Storm
	case Snow:
		return tints.Snow
	case Fog:
		return tints.Fog
	case Overcast:
		return tints.Overcast
	case Windy:
		return tints.Windy
	case Smog:
	}
	return tints.Smog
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
// the view's StarMin ramp. Stars ride nightfall, not darkness alone: the dawn and dusk sky
// is dark enough to pass a darkness gate, yet washes stars out.
func nightStarStrength(s Sky, darkness float32) float32 {
	return max(0, min(1, float32(float32(darkness*s.Transmission().Disc)*s.Nightfall())))
}

// HorizonShare is how far from its zenith color toward its horizon's the sky is gy
// rows down a glass glassH tall, 0..1: it reaches the horizon's color
// view.HorizonAt of the way down.
func HorizonShare(view *world.View, gy float32, glassH uint16) float32 {
	return min(gy/float32(float32(glassH)*view.CitySky.HorizonAt), 1.0)
}
