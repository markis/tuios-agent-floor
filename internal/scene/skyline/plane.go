// Package skyline is the city the office's windows look out on.
package skyline

import (
	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world"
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

// depthOf is how p looks and stands in the view v, its CityDepths by plane:
// distance reads as value, the far plane lifted and hazed toward the horizon,
// the near one darkest and tallest (skyline.rs:77-123).
func depthOf(v *world.CitySky, p Plane) *world.CityDepth { return &v.CityDepths[p] }

// saltOf is what tells p's hashes in v apart from the other planes'.
func saltOf(v *world.CitySky, p Plane) uint32 {
	return uint32(depthOf(v, p).Salt) //nolint:gosec // a theme's salt is from 0 to 2³²-1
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

// Band is the rows the plane's buildings in view may rise over the sill behind
// a glass glassH tall, seen from altitude: the higher the office, the lower the
// nearer planes stand, while the horizon holds (skyline.rs:68).
func (p Plane) Band(view *world.View, glassH int, altitude float32) int {
	d := depthOf(view.CitySky, p)
	kept := 1.0 - min(max(altitude, 0), 1)*float32(d.AltitudePct)/100.0
	return int(float32(layout.Pct(glassH, d.BandPct)) * kept)
}

// ClearRows is the glass rows no plane of view's city reaches, at altitude 0
// (skyline.rs:217). A sky with no city leaves the whole glass clear.
func ClearRows(view *world.View, glassH int) int {
	if view.CitySky == nil {
		return glassH
	}
	tallest := 0
	for _, p := range Planes {
		tallest = max(tallest, p.Band(view, glassH, 0))
	}
	return glassH - tallest
}
