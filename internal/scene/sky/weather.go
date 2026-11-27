// Package sky is the sky as a model: the sun and the moon, the weather a room
// is lit under, and the light they let into the office, then the tones the
// whole picture takes from them. Painters read it through one Sky sampled per
// frame, so no two of them disagree about the hour or the weather. Nothing here
// draws a pixel.
package sky

// Weather is the weather a room is lit under: its transmission, its night
// bounce and its ground tint. The office is always under Clear; the rest are
// the presets pixtuoid's reference snapshots were drawn in.
type Weather uint8

const (
	Clear Weather = iota
	Rain
	Storm
	Snow
	Fog
	Overcast
	Windy
	Smog
)

// AllWeathers is every weather, in canonical order.
var AllWeathers = [...]Weather{Clear, Rain, Storm, Snow, Fog, Overcast, Windy, Smog}

var weatherNames = [...]string{"clear", "rain", "storm", "snow", "fog", "overcast", "windy", "smog"}

// Name is the lowercase name of w.
func (w Weather) Name() string { return weatherNames[w] }

func (w Weather) String() string { return w.Name() }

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
