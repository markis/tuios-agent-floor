package clouds

import (
	"math"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/sky"
	"tuios-agent-floor/internal/scene/world"
)

// band is which of its tones a cloud cell is drawn in (clouds.rs:38 Band): an
// index into lighting.tones.
type band uint8

// The bands, lit to shade.
const (
	lit band = iota
	body
	shade
	// none is no cloud: a cell no mass covers.
	none
)

// lighting is how the sky body lights the clouds at one time of day
// (clouds.rs:512 Lighting).
type lighting struct {
	// dir is the light's lean on the glass, x east and y down.
	dir [2]float32
	// z is its height: a low sun or moon catches only the edges facing it.
	z float32
	// rim is how much of the lit band a low body keeps to the rim.
	rim float32
	// occlude is how deep the base's own shadow is.
	occlude float32
	// tones are lit, body and shade, by band: the view's, mixed by the hour.
	tones [3]pix.RGB
}

// day, sunset and night are the three lights the hour mixes, each where it
// falls from and how it shades a mass (clouds.rs:525-593); their tones are the
// view's CloudDay, CloudSunset and CloudNight.
var (
	day    = lighting{dir: [2]float32{-0.35, -1.0}, z: 0.8, rim: 0.0, occlude: 0.5}
	sunset = lighting{dir: [2]float32{-1.0, 0.15}, z: 0.35, rim: 0.22, occlude: 0.15}
	night  = lighting{dir: [2]float32{0.55, -1.0}, z: 0.3, rim: 0.1, occlude: 0.5}
)

// epsilon32 is f32::EPSILON, float32's machine epsilon.
const epsilon32 float32 = 0x1p-23

// mixed is day, sunset and night mixed by their weights, in the view v's tones
// (clouds.rs:662).
func mixed(v *world.Sky, dayW, sunsetW, nightW float32) lighting {
	total := max(dayW+sunsetW+nightW, epsilon32)
	sw, nw := sunsetW/total, nightW/total
	lerp := func(d, s, n float32) float32 { return d + (s-d)*sw + (n-d)*nw }
	var tones [3]pix.RGB
	for i := range tones {
		ds := v.CloudDay[i].Mix(v.CloudSunset[i], sw/max(1-nw, epsilon32))
		tones[i] = ds.Mix(v.CloudNight[i], nw)
	}
	return lighting{
		dir: [2]float32{
			lerp(day.dir[0], sunset.dir[0], night.dir[0]),
			lerp(day.dir[1], sunset.dir[1], night.dir[1]),
		},
		z:       lerp(day.z, sunset.z, night.z),
		rim:     lerp(day.rim, sunset.rim, night.rim),
		occlude: lerp(day.occlude, sunset.occlude, night.occlude),
		tones:   tones,
	}
}

// lightSteps is each light input's steps: the clouds' bands change with the
// hour at most this often (clouds.rs:782).
const lightSteps float32 = 16.0

// fullDayAltitude is the sun's altitude above which its clouds wear their full
// day tones (clouds.rs:1557).
const fullDayAltitude float32 = 0.3

// lightKey is the light a mass's bands are cut under, in lightSteps
// (clouds.rs:773 LightKey, with no weather: no heaviness, no storm).
type lightKey struct{ night, sunset uint8 }

// quantize is v clamped to 0..1, in steps (clouds.rs:786).
func quantize(v, steps float32) uint8 {
	return uint8(math.Round(float64(max(0, min(1, v)) * steps)))
}

// keyOf is the light s's clouds are drawn under (clouds.rs:878 keyed).
func keyOf(s sky.Sky) lightKey {
	b := s.Body()
	dark := float32(1)
	if b.Kind == sky.Sun {
		dark = 1 - ease(b.Altitude/fullDayAltitude)
	}
	return lightKey{night: quantize(dark, lightSteps), sunset: quantize(sky.GoldenHour(s), lightSteps)}
}

// nightShare is the night k stands for, 0..1.
func (k lightKey) nightShare() float32 { return float32(k.night) / lightSteps }

// lighting is the light k stands for, in the view v's tones (clouds.rs:909-912
// plan).
func (k lightKey) lighting(v *world.Sky) lighting {
	n := k.nightShare()
	s := float32(k.sunset) / lightSteps
	return mixed(v, max(1-n-s, 0), s, n)
}

// How the light shades a mass (clouds.rs:1499, 1544-1549).
const (
	// rimDepth is how far in from the edge it faces a low body's rim light
	// reaches.
	rimDepth float32 = 1.5
	// shadeClimb is how far up a base its shade climbs, a share of the mass's
	// height, before shadeOctaves of its own column.
	shadeClimb float32 = 0.12
	// shadeSeed seeds the climb's noise (clouds.rs:413).
	shadeSeed uint64 = 0x1b5b
	// litCut and bodyCut are the light above which a cell is lit, and above
	// which it is body, with no heaviness.
	litCut  float32 = 0.55
	bodyCut float32 = 0.05
)

// octave is one octave of the shade's climb.
type octave struct{ amp, freq, phase float32 }

// shadeOctaves are the climb's two octaves of the mass's own column.
var shadeOctaves = [2]octave{{0.22, 2.3, 40.0}, {0.14, 6.1, 13.0}}

// band is the band the light leaves (x, y) of m in: the surface's normal
// against the light, the mass shading itself toward its base (clouds.rs:1331,
// never diffuse, no heaviness and no storm).
func (l *lighting) band(m *mass, x, y float32) band {
	const e float32 = 0.25
	hc := m.height(x, y)
	// a sample off every lobe (a closed slit, the fill) is level with here: no
	// cliff at its edge
	at := func(sx, sy float32) float32 {
		if h := m.height(sx, sy); h > 0 {
			return h
		}
		return hc
	}
	gx := (at(x+e, y) - at(x-e, y)) / (2 * e)
	gy := (at(x, y+e) - at(x, y-e)) / (2 * e)
	nx, ny, nz := -gx, -gy, relief
	nn := sqrt32(nx*nx + ny*ny + nz*nz)
	lx, ly, lz := l.dir[0], l.dir[1], l.z
	ln := sqrt32(lx*lx + ly*ly + lz*lz)
	v := (nx*lx + ny*ly + nz*lz) / (nn * ln)
	t := (m.baseAt(x) - y) / max(m.base-m.top(), 1)
	climb := shadeClimb + climbOf(x-m.anchor)
	v -= l.occlude * max(1-t/climb, 0)
	b := shade
	switch {
	case v > litCut+l.rim:
		b = lit
	case v > bodyCut:
		b = body
	}
	if b == shade && t >= climb {
		// shade is the base's alone: a flank turned away stays body
		b = body
	}
	if b == lit && l.rim > 0.01 {
		// a rim: only within its depth of the edge the light falls on
		d := max(sqrt32(lx*lx+ly*ly), epsilon32)
		if m.inside(x+lx/d*rimDepth, y+ly/d*rimDepth) {
			b = body
		}
	}
	return b
}

// climbOf is the shade's climb past shadeClimb at column col of its mass: two
// octaves, never a ruled line.
func climbOf(col float32) float32 {
	var sum float32
	for _, o := range shadeOctaves {
		sum += o.amp * noise(shadeSeed, col*o.freq+o.phase)
	}
	return sum
}
