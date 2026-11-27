package skyline

import (
	"image"
	"math"

	"tuios-office/internal/scene/art"
	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
	"tuios-office/internal/scene/theme"
)

// The tower light (skyline.rs:156-165).
const (
	// beaconIn is one of the tallest near towers in this many that carries a light.
	beaconIn uint32 = 2
	// beaconSalt tells the lights' hashes apart from the planes'.
	beaconSalt uint32 = 0xB1EC
	// beaconPhaseSalt is a separate salt for the light's phase.
	beaconPhaseSalt uint32 = 0x9A5E
)

// Strip is the city behind a window run, one cell per column of the run and row
// of the glass, drawn at the rest beat: no lit window blinks and no tower light
// flashes, so it never changes from frame to frame.
type Strip struct {
	w, h int
	px   []art.Pixel
}

// At is what stands at column x from the run's west end and glass row gy; false
// where the sky shows, off the strip, and on a nil strip.
func (s *Strip) At(x, gy int) (pix.RGB, bool) {
	if s == nil || x < 0 || gy < 0 || x >= s.w || gy >= s.h {
		return pix.RGB{}, false
	}
	p := s.px[gy*s.w+x]
	return p.C, p.Opaque
}

func (s *Strip) put(x, y int, c pix.RGB) {
	if x >= 0 && y >= 0 && x < s.w && y < s.h {
		s.px[y*s.w+x] = art.Pixel{C: c, Opaque: true}
	}
}

// look is what a strip is drawn in: each plane's colors and the hour's darkness.
type look struct {
	colors   [len(Planes)]planeColors
	darkness float32
}

func lookOf(tones *sky.Tones, th *theme.Theme) look {
	l := look{darkness: tones.Darkness}
	for _, p := range Planes {
		l.colors[p] = colorsOf(p, tones, th)
	}
	return l
}

// Draw is pack's city across a run runW wide behind a glass glassH tall, seen
// from altitude, in the colors of tones under th (skyline.rs:452, at 1x).
func Draw(pack *art.Pack, runW, glassH int, altitude float32, tones *sky.Tones, th *theme.Theme) *Strip {
	l := lookOf(tones, th)
	return draw(pack, Stands(pack, runW, glassH, altitude), runW, glassH, &l)
}

// recolorKey is a building as one plane draws it.
type recolorKey struct {
	b *art.Building
	p Plane
}

// draw lays stands far to near on a strip runW by glassH, then every tower light
// over them, so no tower stands over one.
func draw(pack *art.Pack, stands []Stand, runW, glassH int, l *look) *Strip {
	s := &Strip{w: max(runW, 0), h: max(glassH, 0)}
	s.px = make([]art.Pixel, s.w*s.h)
	tallest := tallestNear(pack)
	frames := map[recolorKey]*art.Frame{}
	var lights []image.Point
	for i := range stands {
		st := &stands[i]
		c := &l.colors[st.Plane]
		window := func(index int) pix.RGB { return c.window(lit(st.Plane, st.Hash, index, l.darkness)) }
		if st.Building == nil {
			s.block(st, c.facade, window)
			continue
		}
		key := recolorKey{st.Building, st.Plane}
		f, ok := frames[key]
		if !ok {
			f = st.Building.Art.Recolored(0, overrides(pack, c))
			frames[key] = f
		}
		s.kit(st, f, window)
		if carriesBeacon(st, tallest) && beaconOn(st.Hash) {
			if at, ok := beaconCell(f); ok {
				lights = append(lights, image.Pt(st.X+at.X, st.Top+at.Y))
			}
		}
	}
	for _, at := range lights {
		s.put(at.X, at.Y, l.colors[Near].beacon)
	}
	return s
}

// block draws a plain block from its top to the sill: a window on every other row
// and column, the lit-dot grid a city's windows are read by (skyline.rs:252),
// facade between.
func (s *Strip) block(st *Stand, facade pix.RGB, window func(int) pix.RGB) {
	for ay := range max(s.h-st.Top, 0) {
		for ax := range st.W {
			c := facade
			if ax%2 == 1 && ay%2 == 1 {
				c = window(ay*st.W + ax)
			}
			s.put(st.X+ax, st.Top+ay, c)
		}
	}
}

// kit draws a building's recolored art f, then each of its windows lit or dark.
func (s *Strip) kit(st *Stand, f *art.Frame, window func(int) pix.RGB) {
	for fy := range f.H() {
		for fx := range f.W() {
			if px, _ := f.Get(fx, fy); px.Opaque {
				s.put(st.X+fx, st.Top+fy, px.C)
			}
		}
	}
	for i, pane := range st.Building.Windows {
		c := window(i)
		for _, at := range pane {
			s.put(st.X+at.X, st.Top+at.Y, c)
		}
	}
}

// overrides draws each material's key of pack in its color in c.
func overrides(pack *art.Pack, c *planeColors) map[rune]art.Pixel {
	over := make(map[rune]art.Pixel, len(art.Materials))
	for _, m := range art.Materials {
		over[pack.CityKey(m)] = art.Pixel{C: c.material(m), Opaque: true}
	}
	return over
}

// tallestNear is the height of the tallest building pack stands in the near
// plane; past any height for none (skyline.rs:177).
func tallestNear(pack *art.Pack) int {
	tallest, ok := tallestOf(kitsOf(pack)[Near])
	if !ok {
		return math.MaxInt
	}
	return tallest
}

// carriesBeacon reports whether st carries a light: a near building the pack
// draws as tall as its tallest, one in beaconIn of them. The band crops every
// near tower, so only the art's own height tells the tallest apart
// (skyline.rs:170).
func carriesBeacon(st *Stand, tallest int) bool {
	if st.Plane != Near || st.Building == nil {
		return false
	}
	_, h := st.Building.Size()
	return h >= tallest && hash32(st.Hash^beaconSalt)%beaconIn == 0
}

// beaconOn reports whether the light on a stand hashed hash shines at the rest
// beat: out of step with its neighbors', and held (skyline.rs:188, beat 0).
func beaconOn(hash uint32) bool { return hash32(hash^beaconPhaseSalt)%2 == 0 }

// beaconCell is where a light sits on art f: its first row that draws a pixel,
// and in it the drawn column nearest its middle, the first on a tie, a spire's
// tip (skyline.rs:197, at 1x). False for art that draws nothing.
func beaconCell(f *art.Frame) (image.Point, bool) {
	mid := f.W() / 2
	for fy := range f.H() {
		best := -1
		for fx := range f.W() {
			if px, _ := f.Get(fx, fy); px.Opaque && (best < 0 || absInt(fx-mid) < absInt(best-mid)) {
				best = fx
			}
		}
		if best >= 0 {
			return image.Pt(best, fy), true
		}
	}
	return image.Point{}, false
}

func absInt(v int) int { return max(v, -v) }
