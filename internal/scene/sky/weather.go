// Package sky is the sky as a model: the weather, the sun and the moon,
// lightning's timing, and the light they let into the office, then the tones
// the whole picture takes from them. Painters read it through one Sky sampled
// per frame, so no two of them disagree about the hour, the weather or whether
// lightning is striking. Nothing here draws a pixel.
package sky

import (
	"strings"

	"tuios-office/internal/scene/rng"
)

// Weather is the weather outside the office's windows.
type Weather uint8

const (
	Clear Weather = iota
	Rain
	Storm // rain with lightning
	Snow
	Fog
	Overcast
	Windy // wind-driven rain
	Smog
)

// AllWeathers is every weather, in canonical order.
var AllWeathers = [...]Weather{Clear, Rain, Storm, Snow, Fog, Overcast, Windy, Smog}

var weatherNames = [...]string{"clear", "rain", "storm", "snow", "fog", "overcast", "windy", "smog"}

// Name is the lowercase name of w.
func (w Weather) Name() string { return weatherNames[w] }

func (w Weather) String() string { return w.Name() }

// Falls is whether something falls: rain or snow.
func (w Weather) Falls() bool {
	return w == Rain || w == Storm || w == Windy || w == Snow
}

// ParseWeather is the weather named s, trimmed and case-insensitive.
func ParseWeather(s string) (Weather, bool) {
	s = strings.ToLower(strings.Trim(s, " \t\n\v\f\r"))
	for _, w := range AllWeathers {
		if w.Name() == s {
			return w, true
		}
	}
	return 0, false
}

// Policy is which weather a frame shows: an input of every frame, so two
// offices rendered side by side each show their own. The zero Policy is the
// clock's.
type Policy struct {
	forced   Weather
	isForced bool
}

// ByClock is the clock's pick, one per WeatherCycleMS slot, each slot's last
// TransitionMS easing into the next one's.
func ByClock() Policy { return Policy{} }

// Forced is w, whatever the clock, never mixed.
func Forced(w Weather) Policy { return Policy{forced: w, isForced: true} }

func (p Policy) weatherAtMS(ms uint64) WeatherMix {
	if p.isForced {
		return Pure(p.forced)
	}
	return clockWeather(ms)
}

// Weather slots: how long one weather holds before the next slot picks again,
// and how much of a slot's end the next slot's weather takes to come in, so
// every slot opens on its own weather, pure.
const (
	WeatherCycleMS = 600_000
	TransitionMS   = 120_000
)

// Element is what a transition moves, each across its own stage of it.
type Element int

const (
	Cloud         Element = iota
	Precipitation         // what falls
	Lightning             // whether a storm's strikes fire
)

var elements = [...]Element{Cloud, Precipitation, Lightning}

// course is how a transition changes what falls, which orders its elements.
type course int

const (
	wetting  course = iota // from a dry sky into precipitation
	storming               // from other precipitation into a storm
	shifting               // neither: dry to dry, or one precipitation to another
)

// courseOf is the course from to runs, and whether it runs it backward
// (drying, calming).
func courseOf(from, to Weather) (course, bool) {
	switch {
	case !from.Falls() && to.Falls():
		return wetting, false
	case from.Falls() && !to.Falls():
		return wetting, true
	case to == Storm:
		return storming, false
	case from == Storm:
		return storming, true
	}
	return shifting, false
}

// Shares of a transition. These are variables so that expressions over them run
// in float32 at run time, as the reference's do, not exactly as constants.
var (
	// fallSettle is how far from either end of a transition precipitation
	// settles: a fall landing in the next slot shows by that slot's weather.
	fallSettle float32 = 0.1
	// lightningSettle is the same for lightning.
	lightningSettle float32 = 0.1
)

// stage is a (start, end) span of a transition, as shares of it.
type stage [2]float32

// stages is one course's stage per element.
type stages struct{ cloud, precipitation, lightning stage }

func (s *stages) of(e Element) stage {
	switch e {
	case Cloud:
		return s.cloud
	case Precipitation:
		return s.precipitation
	case Lightning:
	}
	return s.lightning
}

var (
	// The cloud gathers, then the rain falls, a storm's lightning last.
	wettingStages = stages{
		cloud:         stage{0.0, 0.5},
		precipitation: stage{0.5, 1.0 - fallSettle},
		lightning:     stage{0.7, 1.0 - lightningSettle},
	}
	// The rain heavies, then the lightning starts.
	stormingStages = stages{
		cloud:         stage{0.0, 1.0},
		precipitation: stage{fallSettle, 0.5},
		lightning:     stage{0.5, 1.0 - lightningSettle},
	}
	// Everything together.
	shiftingStages = stages{
		cloud:         stage{0.0, 1.0},
		precipitation: stage{fallSettle, 1.0 - fallSettle},
		lightning:     stage{lightningSettle, 1.0 - lightningSettle},
	}
)

func (c course) stages() *stages {
	switch c {
	case wetting:
		return &wettingStages
	case storming:
		return &stormingStages
	case shifting:
	}
	return &shiftingStages
}

// smoothstep is GLSL's Hermite t²(3 − 2t) on t clamped to 0..1: flat at both
// ends, so what it moves leaves and lands without a jolt.
func smoothstep(t float32) float32 {
	t = max(0, min(1, t))
	return float32(t*t) * (3.0 - float32(2.0*t))
}

// WeatherMix is the weather a frame shows: one weather, or, mid-transition,
// the next slot's coming in over it, each Element eased across its own stage.
type WeatherMix struct {
	from, to Weather
	// progress is how far through the transition, 0..1, linear in time; 0 when
	// from == to.
	progress float32
}

// Pure is w alone.
func Pure(w Weather) WeatherMix { return WeatherMix{from: w, to: w} }

// Toward is from giving way to to, progress of the way through the transition.
func Toward(from, to Weather, progress float32) WeatherMix {
	if from == to {
		return Pure(from)
	}
	return WeatherMix{from, to, progress}
}

// Ends is the weather going and the weather coming; one weather twice when pure.
func (m WeatherMix) Ends() [2]Weather { return [2]Weather{m.from, m.to} }

// IsPure is whether one weather holds, none coming in.
func (m WeatherMix) IsPure() bool { return m.from == m.to }

// Incoming is element's share of the incoming weather, 0..1.
func (m WeatherMix) Incoming(e Element) float32 {
	if m.IsPure() {
		return 0
	}
	c, backward := courseOf(m.from, m.to)
	st := c.stages().of(e)
	start, end := st[0], st[1]
	// Run backward, a stage mirrors, so rain stops before the sky clears and
	// lightning before the rain eases.
	if backward {
		start, end = 1.0-end, 1.0-start
	}
	return smoothstep((m.progress - start) / (end - start))
}

// part is a weather with its share of an element.
type part struct {
	w     Weather
	share float32
}

// parts is each weather the frame shows in element, with its share; the shares
// sum to 1.
func (m WeatherMix) parts(e Element) []part {
	in := m.Incoming(e)
	var out []part
	for _, p := range [2]part{{m.from, 1.0 - in}, {m.to, in}} {
		if p.share > 0 {
			out = append(out, p)
		}
	}
	return out
}

// Share is how much of element is w's, 0..1.
func (m WeatherMix) Share(e Element, w Weather) float32 {
	var sum float32
	for _, p := range m.parts(e) {
		if p.w == w {
			sum += p.share
		}
	}
	return sum
}

// Lerp is a per-weather preset value, lerped by element's shares: a pure
// weather's exactly.
func (m WeatherMix) Lerp(e Element, preset func(Weather) float32) float32 {
	var sum float32
	for _, p := range m.parts(e) {
		sum += float32(preset(p.w) * p.share)
	}
	return sum
}

// clockWeather is the clock's weather ms after the Unix epoch: its slot's
// pick, with the next slot's coming in over the slot's last TransitionMS.
func clockWeather(ms uint64) WeatherMix {
	slot, into := ms/WeatherCycleMS, ms%WeatherCycleMS
	if into < WeatherCycleMS-TransitionMS {
		return Pure(slotWeather(slot))
	}
	since := into - (WeatherCycleMS - TransitionMS)
	return Toward(slotWeather(slot), slotWeather(slot+1), float32(since)/float32(TransitionMS))
}

// slotWeather is the weather a slot of WeatherCycleMS picks: one hashed draw.
func slotWeather(slot uint64) Weather {
	switch d := rng.Draw(slot, 1) % 15; {
	case d <= 5:
		return Clear
	case d <= 7:
		return Rain
	case d == 8:
		return Storm
	case d == 9:
		return Snow
	case d == 10:
		return Fog
	case d <= 12:
		return Overcast
	case d == 13:
		return Windy
	}
	return Smog
}

// cityBounce is the city-light bounce reaching the interior at night: a small,
// weather-keyed FLOOR so the room is never pitch black even at a new moon. Snow
// albedo bounces the most; a storm swallows it. Independent of the moon's
// phase, so the night weather-ordering is phase-stable.
func cityBounce(w Weather) float32 {
	switch w {
	case Snow:
		return 0.08
	case Clear:
		return 0.055
	case Windy:
		return 0.05
	case Fog, Smog:
		return 0.045
	case Overcast:
		return 0.035
	case Rain:
		return 0.03
	case Storm:
	}
	return 0.015
}

// rainLevel is how hard w rains, 0 dry .. 1 storm: precipitation you can HEAR,
// so snow and fog are 0.
func rainLevel(w Weather) float32 {
	const rain = 0.6
	switch w {
	case Storm:
		return 1.0
	case Rain:
		return rain
	case Clear, Snow, Fog, Overcast, Windy, Smog:
	}
	return 0
}

// Transmission is how much of the sky body's light the weather lets through to
// the interior: a hard directional beam, a flat diffuse fill, and the disc's own
// visibility.
type Transmission struct{ Direct, Diffuse, Disc float32 }

// TransmissionOf is w's transmission. Storm < Rain in both channels (denser
// cloud), and Overcast, Rain and Storm share one near-zero disc so a thicker
// cloud never shows more of the disc than a thinner one.
func TransmissionOf(w Weather) Transmission {
	switch w {
	case Clear:
		return Transmission{1.00, 0.55, 1.00}
	case Windy:
		return Transmission{0.90, 0.55, 0.95}
	case Snow:
		return Transmission{0.25, 0.70, 0.30}
	case Smog:
		return Transmission{0.30, 0.45, 0.45}
	case Fog:
		return Transmission{0.05, 0.75, 0.10}
	case Overcast:
		return Transmission{0.00, 0.50, 0.05}
	case Rain:
		return Transmission{0.00, 0.40, 0.05}
	case Storm:
	}
	return Transmission{0.00, 0.28, 0.05}
}
