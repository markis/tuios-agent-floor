package sky

import (
	"math"
	"time"

	"tuios-agent-floor/internal/scene/clock"
)

// BodyKind is which body the sky shows.
type BodyKind int

const (
	Sun BodyKind = iota
	Moon
)

// Body is the sky body: sun by day, moon by night (at its rim, lighting
// nothing, while it is below the horizon). Luminance and warmth follow altitude
// (a low body is a longer air path, so dimmer and warmer). The ONE source the
// interior light, the disc and the spill derive from.
type Body struct {
	Kind BodyKind
	// Altitude is 0 at the horizon .. 1 at the apex.
	Altitude float32
	// Azimuth is the progress along this body's arc: 0 as it rises .. 1 as it sets.
	Azimuth float32
	// Warmth is 0 neutral (apex) .. 1 warm/red (horizon).
	Warmth float32
	// Lum is the 0..1 luminance reaching the atmosphere.
	Lum float32
}

// The sun rides the arc over its up-span; the moon's span moves with its age
// (moonArc), and a full moon's is the night.
const (
	sunRiseH float32 = 5.0
	sunSetH  float32 = 20.0
	// moonUpH is how long a moon stays up: the night's length, so a full moon
	// rises at dusk and sets at dawn.
	moonUpH float32 = 9.0
	// nightfallH is how long, after dusk and before dawn, the night takes to
	// come in and to go: the moon's light, the city's glow and the stars ride
	// nightfall up and down across it rather than switching with the body.
	nightfallH float32 = 0.75
	// moonPeakLum is the moon's luminance at a full phase: low enough that a
	// full-moon midnight (plus the cityBounce floor) stays dimmer than a stormy
	// solar noon.
	moonPeakLum float32 = 0.12
	// synodicDays is the mean synodic month: NASA GSFC, "Phases of the Moon 2001
	// to 2100".
	synodicDays float32 = 29.530_588
	// newMoonEpochUnixDays is the MEAN new moon of 2019-11-27 02:56 TT, in unix
	// days (Meeus, Astronomical Algorithms, eq. 49.1, k = 246).
	newMoonEpochUnixDays float32 = 18_227.123
)

// Weights folding the two transmission channels into one interior illuminance,
// calibrated so a CLEAR noon lands at full brightness.
const (
	kBeam float32 = 0.70
	kFill float32 = 0.55
)

var (
	pi32  = float32(math.Pi)
	tau32 = float32(2 * math.Pi)
)

func sin32(x float32) float32 { return float32(math.Sin(float64(x))) }
func cos32(x float32) float32 { return float32(math.Cos(float64(x))) }

// remEuclid is x mod y in 0..|y|, as Rust's f32::rem_euclid.
func remEuclid(x, y float32) float32 {
	r := float32(math.Mod(float64(x), float64(y)))
	if r < 0 {
		return r + float32(math.Abs(float64(y)))
	}
	return r
}

// HourIsDay is whether the sky shows the SUN (not the moon) at hour of day h
// (0..24): the ONE definition of the day/night boundary.
func HourIsDay(h float32) bool { return h >= sunRiseH && h < sunSetH }

// nightfall is how far into the night hour h is, 0..1: zero by day, rising over
// nightfallH after dusk and falling over it before dawn.
func nightfall(h float32) float32 {
	if HourIsDay(h) {
		return 0
	}
	sinceDusk := remEuclid(h-sunSetH, 24.0)
	untilDawn := remEuclid(sunRiseH-h, 24.0)
	return min(min(sinceDusk, untilDawn)/nightfallH, 1.0)
}

// moonArc is the moon's progress along its arc at hour h, 0 as it rises .. 1 as
// it sets, or false while it is down. A full moon rises at dusk; each day of its
// age puts the rise a synodic share of the day later.
func moonArc(h, age float32) (float32, bool) {
	rise := sunSetH + float32(24.0*(age/synodicDays-0.5))
	t := remEuclid(h-rise, 24.0) / moonUpH
	return t, t <= 1.0
}

// bodyAt is the body the sky shows at local hour h, nightfall into the night.
func bodyAt(h, nightfall, moonPhase, moonAge float32) Body {
	if HourIsDay(h) {
		t := (h - sunRiseH) / (sunSetH - sunRiseH)
		altitude := sin32(float32(pi32 * t))
		return Body{Sun, altitude, t, max(0, min(1, 1.0-altitude)), altitude}
	}
	t, up := moonArc(h, moonAge)
	if !up {
		t = 0 // down: it waits at its rim
	}
	altitude := sin32(float32(pi32 * t))
	lum := float32(float32(float32(moonPeakLum*altitude)*moonPhase) * nightfall)
	return Body{Moon, altitude, t, max(0, min(1, 1.0-altitude)), lum}
}

// moonAgeAt is the days into the mean lunation at now: 0 at new moon, half a
// synodic month at full. The reference counts seconds in float32, so the age
// steps as that does.
func moonAgeAt(now time.Time) float32 {
	var unixDays float32
	if secs := now.Unix(); secs >= 0 {
		secsF := float32(secs) + float32(now.Nanosecond())/1_000_000_000
		unixDays = secsF / 86_400.0
	}
	return remEuclid(unixDays-newMoonEpochUnixDays, synodicDays)
}

// moonPhaseAt is the illuminated fraction of the moon (0 new .. 1 full), from
// the synodic month.
func moonPhaseAt(now time.Time) float32 {
	return (1.0 - cos32(float32(tau32*moonAgeAt(now))/synodicDays)) / 2.0
}

// InteriorLight is the light the sky lets into the office.
type InteriorLight struct {
	// Interior is the sun's or moon's light reaching the interior through the
	// atmosphere, 0..1.
	Interior float32
	// Exterior is the glass's daylight: the interior plus the night's city-light
	// minimum, 0..1.
	Exterior float32
}

// Sky is the sky at one instant, sampled once per frame. Fireworks and holidays
// are not modeled yet, so it shows none.
type Sky struct {
	weather    Weather
	body       Body
	moonPhase  float32
	moonWaxing bool
	nightfall  float32
}

// At is the sky at t.Now under w; t.Now's own location gives the local hour.
func At(t clock.Timing, w Weather) Sky {
	now := t.Now
	moonPhase, moonAge := moonPhaseAt(now), moonAgeAt(now)
	h := clock.LocalHour(now)
	nf := nightfall(h)
	return Sky{
		weather:    w,
		body:       bodyAt(h, nf, moonPhase, moonAge),
		moonPhase:  moonPhase,
		moonWaxing: moonAge < synodicDays/2.0,
		nightfall:  nf,
	}
}

// Weather is the weather the frame shows.
func (s Sky) Weather() Weather { return s.weather }

// Body is the sky body.
func (s Sky) Body() Body { return s.body }

// Transmission is the weather's transmission.
func (s Sky) Transmission() Transmission { return TransmissionOf(s.weather) }

// MoonPhase is the illuminated fraction of the moon at this instant.
func (s Sky) MoonPhase() float32 { return s.moonPhase }

// MoonWaxing is whether the moon is waxing (new to full) rather than waning at
// this instant: the side its lit limb faces.
func (s Sky) MoonWaxing() bool { return s.moonWaxing }

// Nightfall is how far into the night this instant is, 0..1.
func (s Sky) Nightfall() float32 { return s.nightfall }

// Light is the light the sky lets into the office.
func (s Sky) Light() InteriorLight {
	through := s.Transmission()
	// The moon casts no USABLE direct beam: a moonlit night must never out-light
	// a cloudy solar noon, so the moon's illuminance is diffuse-fill only.
	var direct float32
	if s.body.Kind == Sun {
		direct = through.Direct
	}
	fill := float32(direct*kBeam) + float32(through.Diffuse*kFill)
	interior := max(0, min(1, float32(s.body.Lum*fill)))
	nightMin := float32(cityBounce(s.weather) * s.nightfall)
	return InteriorLight{Interior: interior, Exterior: min(interior+nightMin, 1.0)}
}
