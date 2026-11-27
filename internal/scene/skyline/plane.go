// Package skyline is the city the office's windows look out on.
package skyline

import "tuios-office/internal/scene/layout"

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

// depth is how a plane stands: the share of the glass its buildings may fill, and
// how much of that the office's altitude takes (skyline.rs:97-123).
type depth struct{ bandPct, altitudePct int }

// depths is every plane's depth, by plane.
var depths = [...]depth{
	Far:  {bandPct: 30, altitudePct: 0},
	Mid:  {bandPct: 50, altitudePct: 20},
	Near: {bandPct: 65, altitudePct: 45},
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
