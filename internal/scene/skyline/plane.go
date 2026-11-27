// Package skyline is the city the office's windows look out on.
package skyline

import (
	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/layout"
)

// Plane is one of the three depths the city stands in, far to near.
type Plane int

// The planes, far to near.
const (
	Far Plane = iota
	Mid
	Near
)

// Planes is every plane, far to near.
var Planes = [...]Plane{Far, Mid, Near}

// depth is how a plane looks and stands: distance reads as value, the far plane
// lifted and hazed toward the horizon, the near one darkest and tallest
// (skyline.rs:77-123).
type depth struct {
	// salt tells the plane's hashes apart from the others'.
	salt uint32
	// lift is how many ramp stops its materials sit over the hour's building tone.
	lift int
	// haze is how far everything in it fades toward the horizon.
	haze float32
	// litNightPct is the percent of its windows lit at full dark.
	litNightPct uint32
	// bandPct is the most of the glass, in percent, its buildings rise over the
	// sill; altitudePct the percent of that band a view from the highest floor loses.
	bandPct, altitudePct int
	// gap is the least and the most columns after each of its buildings.
	gap [2]int
}

// depths is every plane's depth, by plane (skyline.rs:97-123).
var depths = [...]depth{
	Far:  {salt: 3, lift: 2, haze: 0.5, litNightPct: 40, bandPct: 30, altitudePct: 0, gap: [2]int{0, 1}},
	Mid:  {salt: 41, lift: 1, haze: 0.25, litNightPct: 50, bandPct: 50, altitudePct: 20, gap: [2]int{0, 2}},
	Near: {salt: 97, lift: 0, haze: 0, litNightPct: 55, bandPct: 65, altitudePct: 45, gap: [2]int{2, 7}},
}

// cityPlane is the pack's plane of the same depth; false for the far plane,
// which is the painter's own plain blocks (skyline.rs:56).
func (p Plane) cityPlane() (art.CityPlane, bool) {
	switch p {
	case Mid:
		return art.MidPlane, true
	case Near:
		return art.NearPlane, true
	case Far:
	}
	return 0, false
}

// Band is the rows the plane's buildings may rise over the sill behind a glass
// glassH tall, seen from altitude: the higher the office, the lower the nearer
// planes stand, while the horizon holds (skyline.rs:68).
func (p Plane) Band(glassH int, altitude float32) int {
	d := depths[p]
	kept := 1.0 - min(max(altitude, 0), 1)*float32(d.altitudePct)/100.0
	return int(float32(layout.Pct(glassH, d.bandPct)) * kept)
}

// ClearRows is the glass rows no plane reaches, at altitude 0 (skyline.rs:217).
func ClearRows(glassH int) int {
	tallest := 0
	for _, p := range Planes {
		tallest = max(tallest, p.Band(glassH, 0))
	}
	return glassH - tallest
}
