package sky

import (
	"math"
	"time"

	"tuios-office/internal/scene/clock"
	"tuios-office/internal/scene/rng"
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

// Lightning: one strike per bucket this long, at a hashed offset; a much faster
// cadence reads as a hyperactive storm. A slot's start is a bucket's start on
// every moving tier's loop clock, so no strike runs into the next slot's
// weather (TestSlotsStartOnEveryTiersLightningBuckets).
const lightningPeriodMS = 15000

// strikePhaseMS is how long each of a strike's phases holds: a whole Full beat,
// so the beat neither skips one nor stretches it.
const strikePhaseMS = clock.FullTickMS

// StrikePhase is one phase of a strike's flicker: the primary strike, a brief
// dim, an after-flash, so it reads as a flicker rather than a single blink.
type StrikePhase int

const (
	NoStrike StrikePhase = iota
	Primary
	Dim
	After
)

var strike = [...]StrikePhase{Primary, Dim, After}

// Level is the flash the phase lights the sky with, 0 for none.
func (p StrikePhase) Level() float32 {
	switch p {
	case Primary:
		return 1.0
	case Dim:
		return 0.15
	case After:
		return 0.55
	case NoStrike:
	}
	return 0
}

// strikeGapMS is the least dark time between one strike's end and the next's
// start, so two strikes never put more than three flashes in a second.
const strikeGapMS = 1000

var lightning = clock.FlashSchedule{
	PeriodMS: lightningPeriodMS,
	PhaseMS:  strikePhaseMS,
	Phases:   uint64(len(strike)),
	GapMS:    strikeGapMS,
}.Floored()

// strikeMS is how long one strike's phases last together.
var strikeMS = lightning.RunMS()

// strikeStart is when bucket's strike starts, in loop ms: its offset is a hash
// of the bucket, so strikes don't fire on a metronome.
func strikeStart(bucket uint64) uint64 {
	return lightning.Start(bucket, rng.Draw(bucket, 1))
}

// strikes is whether bucket's strike fires under a sky storm of storm, 0..1: a
// fixed draw per bucket against the share, so a storm coming in only adds
// strikes and never moves one.
func strikes(bucket uint64, storm float32) bool {
	const mantissa = 24
	draw := rng.Draw(bucket, 2) >> (64 - mantissa)
	return float32(draw) < float32(storm*float32(uint64(1)<<mantissa))
}

// strikePhaseAt is the phase of the strike beat falls in under p, or NoStrike
// when not mid-strike or at rest.
func strikePhaseAt(beat clock.Beat, p Policy) StrikePhase {
	if beat.IsRest() {
		return NoStrike
	}
	bucket := lightning.Bucket(beat.MS())
	start := strikeStart(bucket)
	phase, ok := lightning.Phase(beat.MS(), start)
	if !ok {
		return NoStrike
	}
	// The storm's share at the strike's start: the share moving mid-strike would
	// otherwise cut its phases short of strikePhaseMS.
	storm := p.weatherAtMS(beat.WallMS(start)).Share(Lightning, Storm)
	if !strikes(bucket, storm) {
		return NoStrike
	}
	return strike[phase]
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
	policy     Policy
	weather    WeatherMix
	body       Body
	moonPhase  float32
	moonWaxing bool
	nightfall  float32
	strike     StrikePhase
}

// At is the sky at t.Now under p; t.Now's own location gives the local hour.
func At(t clock.Timing, p Policy) Sky {
	now := t.Now
	moonPhase, moonAge := moonPhaseAt(now), moonAgeAt(now)
	h := clock.LocalHour(now)
	nf := nightfall(h)
	return Sky{
		policy:     p,
		weather:    p.weatherAtMS(clock.EpochMS(now)),
		body:       bodyAt(h, nf, moonPhase, moonAge),
		moonPhase:  moonPhase,
		moonWaxing: moonAge < synodicDays/2.0,
		nightfall:  nf,
		strike:     strikePhaseAt(t.Beat, p),
	}
}

// Weather is the weather the frame shows.
func (s Sky) Weather() WeatherMix { return s.weather }

// Policy is the policy this sky was sampled under: the weather at any other
// instant.
func (s Sky) Policy() Policy { return s.policy }

// Body is the sky body.
func (s Sky) Body() Body { return s.body }

// Transmission is the weather's transmission, each channel lerped by the
// clouds' share.
func (s Sky) Transmission() Transmission {
	channel := func(of func(Transmission) float32) float32 {
		return s.weather.Lerp(Cloud, func(w Weather) float32 { return of(TransmissionOf(w)) })
	}
	return Transmission{
		Direct:  channel(func(t Transmission) float32 { return t.Direct }),
		Diffuse: channel(func(t Transmission) float32 { return t.Diffuse }),
		Disc:    channel(func(t Transmission) float32 { return t.Disc }),
	}
}

// MoonPhase is the illuminated fraction of the moon at this instant.
func (s Sky) MoonPhase() float32 { return s.moonPhase }

// MoonWaxing is whether the moon is waxing (new to full) rather than waning at
// this instant: the side its lit limb faces.
func (s Sky) MoonWaxing() bool { return s.moonWaxing }

// Nightfall is how far into the night this instant is, 0..1.
func (s Sky) Nightfall() float32 { return s.nightfall }

// Strike is the phase of the strike under way at this instant, or NoStrike.
func (s Sky) Strike() StrikePhase { return s.strike }

// Flash is the lightning envelope at this instant: its strike's level, or 0.
func (s Sky) Flash() float32 { return s.strike.Level() }

// Rain is rainLevel under this sky's weather.
func (s Sky) Rain() float32 { return s.weather.Lerp(Precipitation, rainLevel) }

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
	nightMin := float32(s.weather.Lerp(Cloud, cityBounce) * s.nightfall)
	return InteriorLight{Interior: interior, Exterior: min(interior+nightMin, 1.0)}
}
