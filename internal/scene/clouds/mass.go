// Package clouds is the CPU's last ten minutes in the office's windows: each
// closed slice of the history hangs pixtuoid's cumulus masses over its own
// stretch of the time axis, more and bigger the busier the slice, the oldest at
// the west end. The masses, their light and their rasters are ported from
// pixtuoid's clouds.rs; the table from load to masses, the axis and the cache
// are this package's own.
//
// Every length is in cells: x in a slice's own frame (its moment at 0) until a
// layer lays it, y from the glass's top.
package clouds

import (
	"math"
	"slices"

	"tuios-office/internal/scene/rng"
)

// lobe is one round of a mass: its center and radius (clouds.rs:30).
type lobe struct{ x, y, r float32 }

// depth is how deep in the sky a mass hangs: a far one leans most to the sky
// behind (clouds.rs:46 Layer).
type depth int

// The depths, far to near.
const (
	far depth = iota
	mid
	near
)

// depths is every depth, far to near: the order a layer lays its masses in.
var depths = [...]depth{far, mid, near}

// skyMix is how much a mass at d leans to its row's sky (clouds.rs:55).
func (d depth) skyMix() float32 {
	switch d {
	case far:
		return 0.55
	case mid:
		return 0.25
	case near:
	}
	return 0
}

// mass is one cloud: its lobes over a flat base (clouds.rs:73 Mass, no weather
// and no drift: a layer lays it at its slice's column).
type mass struct {
	depth depth
	lobes []lobe
	base  float32
	// seed is its base's waver's.
	seed uint64
	// anchor is its west extent, what its own noise keys on.
	anchor float32
}

// span is a west and an east extent, in cells.
type span struct{ west, east float32 }

// extent is the west and east extent of lobes (clouds.rs:103).
func extent(lobes []lobe) span {
	e := span{west: math.MaxFloat32, east: -math.MaxFloat32}
	for _, l := range lobes {
		e.west = min(e.west, l.x-l.r)
		e.east = max(e.east, l.x+l.r)
	}
	return e
}

// newMass is a mass of lobes over base at d, its waver seeded at seed and
// anchored at its west extent (clouds.rs:124 deck's anchor).
func newMass(d depth, lobes []lobe, base float32, seed uint64) mass {
	return mass{depth: d, lobes: lobes, base: base, seed: seed, anchor: extent(lobes).west}
}

// extent is its west and east extent (clouds.rs:138).
func (m *mass) extent() span { return extent(m.lobes) }

// top is its top row (clouds.rs:143).
func (m *mass) top() float32 {
	t := float32(math.MaxFloat32)
	for _, l := range m.lobes {
		t = min(t, l.y-l.r)
	}
	return t
}

// baseAt is the flat base at x, wavering a little by column (clouds.rs:151).
func (m *mass) baseAt(x float32) float32 {
	local := (x - m.anchor) / baseWaverPeriod
	return m.base + baseWaver*noise(m.seed, local) - baseWaver/2
}

// solid is whether (x, y) is in a lobe, in a skirt under one, or in a short
// crease between two in one column; never under the base (clouds.rs:187).
func (m *mass) solid(x, y float32) bool {
	if y > m.baseAt(x) {
		return false
	}
	for _, l := range m.lobes {
		dx, dy := x-l.x, y-l.y
		if dx*dx+dy*dy <= l.r*l.r {
			return true
		}
	}
	// a skirt down to the base, narrowing slowly: the base is flat, its ends
	// slant (no bowl, no wall)
	for _, l := range m.lobes {
		if y >= l.y && abs32(x-l.x) <= l.r*(1-skirt*(y-l.y)/l.r) {
			return true
		}
	}
	above, below := false, false
	for _, l := range m.lobes {
		dx := x - l.x
		if abs32(dx) < l.r {
			half := sqrt32(l.r*l.r - dx*dx)
			above = above || (y-crease < l.y+half && l.y+half < y)
			below = below || (y < l.y-half && l.y-half < y+crease)
		}
	}
	return above && below
}

// inside is solid, with any slit narrower than slit closed: a hairline gap
// through a mass reads as a wisp of smoke (clouds.rs:220).
func (m *mass) inside(x, y float32) bool {
	return m.solid(x, y) || (m.solid(x-slit, y) && m.solid(x+slit, y))
}

// height is the mass as a surface: each lobe a dome, joined by a soft max, so
// the creases between lobes are valleys, not cracks (clouds.rs:226).
func (m *mass) height(x, y float32) float32 {
	var acc float32
	for _, l := range m.lobes {
		dx, dy := x-l.x, y-l.y
		if h := l.r*l.r - dx*dx - dy*dy; h > 0 {
			e := domeEase * l.r
			acc += exp32(smooth * (sqrt32(h+e*e) - e))
		}
	}
	if acc > 0 {
		return log32(acc) / smooth
	}
	return 0
}

// A mass's form (clouds.rs:248-266).
const (
	baseWaver       float32 = 1.2
	baseWaverPeriod float32 = 5.0
	// skirt is how fast a skirt narrows per lobe radius down.
	skirt float32 = 0.3
	// crease is the longest gap between two lobes in one column that fills.
	crease float32 = 1.5
	// slit is a gap within one mass this narrow: a notch, not sky.
	slit float32 = 2.0
	// bumpFrom is the radius from which a lobe carries bumps on its upper rim.
	bumpFrom float32 = 3.5
	// domeEase is a dome eased at its rim, as a share of its radius.
	domeEase float32 = 0.3
	// smooth is the soft max's sharpness: lower melts lobes together.
	smooth float32 = 3.0
	// relief is the surface normal's depth: lower rounds the lobes.
	relief float32 = 0.5
	// closeReach is the closing's reach, CLOSE: a notch narrower fills.
	closeReach float32 = 1.0
)

// A cumulus's crown, flanks and skirt (clouds.rs:271-292): shares of its width
// and its lobes' radii.
const (
	crownSecond   float32 = 0.5
	crownSit      float32 = 0.9
	flankMore     float32 = 2.0
	skirtPitch    float32 = 3.0
	skirtLobesMin         = 2
	skirtFrom     float32 = 0.45
	skirtSpan     float32 = 0.9
	skirtJitter   float32 = 0.6
	skirtSit      float32 = 0.6
)

// The ranges a cumulus draws from (clouds.rs:272-288).
var (
	crownR     = [2]float32{0.26, 0.36}
	crownSway  = [2]float32{-0.18, 0.18}
	flankR     = [2]float32{0.14, 0.24}
	flankReach = [2]float32{0.22, 0.46}
	flankSink  = [2]float32{0.4, 0.8}
	skirtR     = [2]float32{0.12, 0.2}
)

// cumulus is a heap: one or two big top lobes, smaller side lobes, a filled base
// (clouds.rs:295). The draws run in the reference's order.
func cumulus(r *rng.Stream, cx, base, width, height float32) []lobe {
	crowns := 1
	if r.U() < crownSecond {
		crowns++
	}
	n := max(int(width/skirtPitch), skirtLobesMin)
	// each side draws at most int(flankMore) flanks
	lobes := make([]lobe, 0, crowns+2*int(flankMore)+n)
	for range crowns {
		rad := width * r.Between(crownR[0], crownR[1])
		x := cx + width*r.Between(crownSway[0], crownSway[1])
		lobes = append(lobes, lobe{x: x, y: base - height + rad*crownSit, r: rad})
	}
	for _, side := range [2]float32{-1, 1} {
		flanks := 1 + int(r.U()*flankMore)
		for range flanks {
			rad := width * r.Between(flankR[0], flankR[1])
			x := cx + side*width*r.Between(flankReach[0], flankReach[1])
			lobes = append(lobes, lobe{x: x, y: base - rad*r.Between(flankSink[0], flankSink[1]), r: rad})
		}
	}
	for i := range n {
		rad := width * r.Between(skirtR[0], skirtR[1])
		x := cx - width*skirtFrom + width*skirtSpan*(float32(i)+r.U()*skirtJitter)/float32(n)
		lobes = append(lobes, lobe{x: x, y: base - rad*skirtSit, r: rad})
	}
	return lobes
}

// A rim bump (clouds.rs:384-387): the chance of a third, the arc it sits on in
// half-turns, its radius as a share of its lobe's, and how far its radius sinks
// it in.
const (
	bumpThird float32 = 0.5
	bumpInset float32 = 0.4
)

var (
	bumpArc = [2]float32{1.1, 1.9}
	bumpR   = [2]float32{0.3, 0.45}
)

// bumped is a heap's lobes with their bumps on, and each lobe's parent: the
// index of the heap's lobe it is, or sits on.
type bumped struct {
	lobes   []lobe
	parents []int
}

// cauliflower is lobes with every big lobe's arc broken by two or three smaller
// bumps on its upper rim, so no silhouette is one clean circle (clouds.rs:391).
func cauliflower(lobes []lobe, seed uint64) bumped {
	r := rng.NewStream(seed)
	out := slices.Clone(lobes)
	parents := make([]int, len(lobes), len(lobes)*2)
	for i := range parents {
		parents[i] = i
	}
	for i, l := range lobes {
		if l.r < bumpFrom {
			continue
		}
		bumps := 2
		if r.U() < bumpThird {
			bumps++
		}
		for range bumps {
			// the upper half, y down
			a := pi32 * r.Between(bumpArc[0], bumpArc[1])
			b := l.r * r.Between(bumpR[0], bumpR[1])
			out = append(out, lobe{x: l.x + cos32(a)*(l.r-b*bumpInset), y: l.y + sin32(a)*(l.r-b*bumpInset), r: b})
			parents = append(parents, i)
		}
	}
	return bumped{lobes: out, parents: parents}
}

// noise is 0..1 value noise along x, one lattice point per cell, smoothstepped
// (clouds.rs:23).
func noise(seed uint64, x float32) float32 {
	i := floor32(x)
	f := ease(x - i)
	at := func(k float32) float32 {
		n := uint64(int64(k)) //nolint:gosec // a lattice index, which wraps as the reference's `as i64 as u64`
		return float32(rng.Draw(seed, n)%1000) / 1000
	}
	return at(i) + (at(i+1)-at(i))*f
}

// ease is a share eased in and out, clamped to 0..1: GLSL's smoothstep
// (clouds.rs:1573, anim.rs:43).
func ease(t float32) float32 {
	t = max(0, min(1, t))
	return t * t * (3 - 2*t)
}

var pi32 = float32(math.Pi)

func abs32(x float32) float32   { return float32(math.Abs(float64(x))) }
func sqrt32(x float32) float32  { return float32(math.Sqrt(float64(x))) }
func exp32(x float32) float32   { return float32(math.Exp(float64(x))) }
func log32(x float32) float32   { return float32(math.Log(float64(x))) }
func sin32(x float32) float32   { return float32(math.Sin(float64(x))) }
func cos32(x float32) float32   { return float32(math.Cos(float64(x))) }
func floor32(x float32) float32 { return float32(math.Floor(float64(x))) }
func ceil32(x float32) float32  { return float32(math.Ceil(float64(x))) }
