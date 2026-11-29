package skyline

import (
	"math"

	"tuios-agent-floor/internal/scene/art"
	"tuios-agent-floor/internal/scene/layout"
	"tuios-agent-floor/internal/scene/world"
)

// Stand is one building standing in a plane, its top-left in columns from the
// run's west end and rows from the glass's top. Top is where the art's first row
// sits: a building taller than its band has its feet below the sill.
type Stand struct {
	Plane     Plane
	X, Top, W int
	// Building is the pack's building; nil for a plain block, W wide, standing
	// to the sill.
	Building *art.Building
	// Hash is what every choice about the stand keys off.
	Hash uint32
}

// Stands is pack's city in view across a run runW wide behind a glass glassH
// tall, seen from altitude (0 at the ground floor, 1 at the highest an office
// can have), far to near. A plane the pack stands no building in gets plain
// blocks, so every depth reads (skyline.rs:265).
func Stands(pack *art.Pack, view *world.View, runW, glassH int, altitude float32) []Stand {
	kits := kitsOf(pack)
	bands := bandsOf(view, &kits, glassH, altitude)
	var stands []Stand
	for _, p := range Planes {
		if bands[p] > 0 {
			stands = appendPlane(view.CitySky, stands, p, kits[p], bands[p], runW, glassH)
		}
	}
	return stands
}

// kitsOf is the buildings pack stands in each plane, in name order; none in the
// far plane.
func kitsOf(pack *art.Pack) [len(Planes)][]*art.Building {
	var kits [len(Planes)][]*art.Building
	if pack == nil {
		return kits
	}
	for _, p := range Planes {
		cp, ok := p.cityPlane()
		if !ok {
			continue
		}
		for _, b := range pack.Buildings() {
			if b.StandsIn(cp) {
				kits[p] = append(kits[p], b)
			}
		}
	}
	return kits
}

// bandsOf is each plane's band in view, near to far each held to the tallest the
// plane in front of it stands, so no plane rises above the one in front.
func bandsOf(view *world.View, kits *[len(Planes)][]*art.Building, glassH int, altitude float32) [len(Planes)]int {
	var bands [len(Planes)]int
	inFront := math.MaxInt
	for i := len(Planes) - 1; i >= 0; i-- {
		p := Planes[i]
		band := min(p.Band(view, glassH, altitude), inFront)
		bands[p] = band
		inFront = band
		if tallest, ok := tallestOf(kits[p]); ok {
			inFront = min(tallest, band)
		}
	}
	return bands
}

// tallestOf is the height of the tallest of kit; false for none.
func tallestOf(kit []*art.Building) (int, bool) {
	tallest := 0
	for _, b := range kit {
		_, h := b.Size()
		tallest = max(tallest, h)
	}
	return tallest, len(kit) > 0
}

// appendPlane appends plane p's stands in v, west to east from just west of the
// run to past its east end: each a pick of kit, or where kit is empty a plain
// block the view's BlockW wide and BlockHPct of the band tall; then the plane's
// gap. The first starts up to the view's WestJitter-1 columns west of the run,
// so the planes' edges do not line up (skyline.rs:126-132).
func appendPlane(v *world.CitySky, stands []Stand, p Plane, kit []*art.Building, band, runW, glassH int) []Stand {
	d, salt := depthOf(v, p), saltOf(v, p)
	x := -int(hash32(salt) % uint32(v.WestJitter)) //nolint:gosec // a theme's jitter is from 1 to 64
	last := -1
	for slot := uint32(0); x < runW; slot++ {
		n := hash32(salt + slot*131)
		s := Stand{Plane: p, X: x, Hash: n}
		if len(kit) == 0 {
			s.W = pickIn(v.BlockW, n)
			s.Top = glassH - max(layout.Pct(band, pickIn(v.BlockHPct, n^0x5A5A)), 1)
		} else {
			pick := int(uint64(n) % uint64(len(kit))) //nolint:gosec // below len(kit), an int
			if len(kit) > 1 && pick == last {
				pick = (pick + 1) % len(kit)
			}
			last = pick
			s.Building = kit[pick]
			w, h := s.Building.Size()
			s.W, s.Top = w, glassH-min(h, band)
		}
		stands = append(stands, s)
		x += s.W + pickIn(d.Gap, n^0x7777)
	}
	return stands
}
