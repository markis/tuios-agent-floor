package pix

import (
	"math"
	"sync"
)

// The color maths of the reference's sprite/mod.rs, in float32 in the same
// order of operations. Where float32 has no Go function (pow, cbrt, sin/cos,
// atan2, hypot) the float64 one in package math is converted.
//
// The formulas are the published ones: the sRGB transfer function of
// IEC 61966-2-1, and Björn Ottosson's Oklab, its conversions as in his sample
// code (public domain, also MIT) and its polar form,
// https://bottosson.github.io/posts/oklab/.
//
// The reference takes its color spaces from the Rust crate palette 0.7.7 (MIT
// OR Apache-2.0), which follows the same sample. None of the crate's own code is
// here; what is matched is how it behaves:
//
//   - an sRGB color's OKLab lightness is clamped to 0..1;
//   - the polar form keeps its hue in degrees, from 0 to 360, so it goes to
//     degrees and back in float32;
//   - a channel is in gamut from 0 to 1, both included, and clamps to that;
//   - the distance of two colors is the Euclidean one in OKLab;
//   - a channel becomes 8 bits by scaling to 255 and rounding half to even,
//     held to 0..255.
//
// Results can differ from the reference by one level here and there: the crate
// uses reciprocal and fused forms of the transfer function and another route to
// the same hue.

const (
	// rampLightnessStep is the share of the distance left to white or black
	// one ramp level covers.
	rampLightnessStep float32 = 0.1
	// rampHuePull is how far one ramp level pulls a color toward the warm or
	// cool hue, in OKLab chroma.
	rampHuePull float32 = 0.006
	// rampWarmHueDeg and rampCoolHueDeg are the OKLCH hues highlights and
	// shadows pull toward: amber and blue-violet.
	rampWarmHueDeg float32 = 80.0
	rampCoolHueDeg float32 = 280.0

	// gamutJND is one just-noticeable ΔE-OK, the farthest a clipped color may
	// land from its target.
	gamutJND float32 = 0.02
	// gamutEpsilon is where the chroma search stops.
	gamutEpsilon float32 = 0.0001

	// MaxRampLevel is the furthest a ramp level may step either way. Changing
	// it recolors every ramp, since it sets the headroom the steps share.
	MaxRampLevel = 10

	rampMemoCap = 1 << 12
)

// degPerRad is f32::to_degrees's factor and radsPerDeg f32::PI / 180.0 as
// f32::to_radians divides it; both are float32 values, pinned by a test.
const degPerRad float32 = 57.2957795130823208767981548141051703

var (
	pi32       = float32(math.Pi)
	radsPerDeg = pi32 / 180.0
)

func f32(x float64) float32 { return float32(x) }

func powf(x, y float32) float32 { return float32(math.Pow(float64(x), float64(y))) }
func cbrtf(x float32) float32   { return float32(math.Cbrt(float64(x))) }
func sqrtf(x float32) float32   { return float32(math.Sqrt(float64(x))) }
func hypotf(x, y float32) float32 {
	return float32(math.Hypot(float64(x), float64(y)))
}
func atan2f(y, x float32) float32 { return float32(math.Atan2(float64(y), float64(x))) }

type sinCos struct{ sin, cos float32 }

func sincosf(x float32) sinCos {
	s, c := math.Sincos(float64(x))
	return sinCos{float32(s), float32(c)}
}

type oklab struct{ l, a, b float32 }

type memoKey struct {
	c     RGB
	level int8
}

var (
	rampMu   sync.Mutex
	rampMemo = map[memoKey]RGB{}
)

// Ramp is c `level` steps along a hue-shifted ramp: lighter and warmer above
// zero, darker and cooler below, itself at zero. Levels beyond ±127 count as
// ±127.
//
// Stepped in OKLab, a level covers a share of the distance left to white or
// black, at least a JND where that fits. A step past the gamut gives up
// chroma before that lightness, so a highlight pales.
func (c RGB) Ramp(level int) RGB {
	level = max(-127, min(127, level))
	if level == 0 {
		return c
	}
	key := memoKey{c, int8(level)}
	rampMu.Lock()
	if v, ok := rampMemo[key]; ok {
		rampMu.Unlock()
		return v
	}
	rampMu.Unlock()
	steps := rampRun(c, level > 0, abs(level))
	v := steps[len(steps)-1]
	rampMu.Lock()
	if len(rampMemo) >= rampMemoCap {
		clear(rampMemo)
	}
	rampMemo[key] = v
	rampMu.Unlock()
	return v
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
}

// rampRun is the first n steps of c's ramp, lit or not.
func rampRun(c RGB, lit bool, n int) []RGB {
	base := c.oklab()
	out := make([]RGB, 0, n)
	at := rampShade{c, base.l}
	for steps := 1; steps <= n; steps++ {
		at = rampStep(base, uint8(steps), lit, at.c, at.aim)
		out = append(out, at.c)
	}
	return out
}

// rampShade is one level of a ramp, and the lightness it aims at.
type rampShade struct {
	c   RGB
	aim float32
}

// rampStep is level `steps` past prev (aimed at prevAim).
func rampStep(base oklab, steps uint8, lit bool, prev RGB, prevAim float32) rampShade {
	keep := powf(1.0-rampLightnessStep, float32(steps))
	var own, hue, toward float32
	if lit {
		own, hue, toward = 1.0-(1.0-base.l)*keep, rampWarmHueDeg, 1.0
	} else {
		own, hue, toward = base.l*keep, rampCoolHueDeg, -1.0
	}
	to := sincosf(hue * radsPerDeg)
	pull := rampHuePull * float32(steps)
	a, b := base.a+pull*to.cos, base.b+pull*to.sin
	room := prevAim
	if lit {
		room = 1.0 - prevAim
	}
	// One share held back keeps the last declarable level off white or black.
	shares := max(MaxRampLevel-int(steps), 0) + 2
	gap := min(gamutJND, room/float32(shares))
	var aim float32
	if lit {
		aim = max(own, prevAim+gap)
	} else {
		aim = min(own, prevAim-gap)
	}
	// Rounding to 8 bits can still land on prev: push on past it.
	below := prev.Lightness()
	l, nudge := aim, gamutEpsilon
	for {
		c := rgbFromOklabWithin(oklab{l, a, b}, gap/2.0)
		var past bool
		if lit {
			past = c.Lightness() > below
		} else {
			past = c.Lightness() < below
		}
		if past || (lit && l >= 1.0) || (!lit && l <= 0.0) {
			return rampShade{c, aim}
		}
		l += toward * nudge
		nudge *= 2.0
	}
}

// Mix is the color t of the way from c to o, t clamped to 0..1, interpolated
// in OKLab so a mix's lightness moves evenly with t.
func (c RGB) Mix(o RGB, t float32) RGB {
	t = max(0, min(1, t))
	a, b := c.oklab(), o.oklab()
	return rgbFromOklabWithin(oklab{
		a.l + (b.l-a.l)*t,
		a.a + (b.a-a.a)*t,
		a.b + (b.b-a.b)*t,
	}, gamutJND)
}

// Lightness is how light c looks, from black at 0 to white at 1: OKLab's L.
func (c RGB) Lightness() float32 { return c.oklab().l }

// srgbToLinear decodes one sRGB channel in 0..1 to linear light.
func srgbToLinear(x float32) float32 {
	if x <= 0.04045 {
		return x / 12.92
	}
	return powf((x+0.055)/1.055, 2.4)
}

// srgbFromLinear encodes linear light as an sRGB channel.
func srgbFromLinear(x float32) float32 {
	if x <= 0.0031308 {
		return 12.92 * x
	}
	return 1.055*powf(x, 1.0/2.4) - 0.055
}

func u8ToUnit(v uint8) float32 { return float32(v) / 255 }

// unitToU8 scales to 0..255, rounding half to even, and saturates.
func unitToU8(x float32) uint8 {
	v := float64(x) * 255
	if !(v > 0) {
		return 0
	}
	if v >= 255 {
		return 255
	}
	return uint8(math.RoundToEven(v))
}

func (c RGB) oklab() oklab {
	o := linearToOklab(
		srgbToLinear(u8ToUnit(c.R)),
		srgbToLinear(u8ToUnit(c.G)),
		srgbToLinear(u8ToUnit(c.B)),
	)
	o.l = max(0, min(1, o.l))
	return o
}

func linearToOklab(r, g, b float32) oklab {
	l := f32(0.4122214708)*r + f32(0.5363325363)*g + f32(0.0514459929)*b
	m := f32(0.2119034982)*r + f32(0.6806995451)*g + f32(0.1073969566)*b
	s := f32(0.0883024619)*r + f32(0.2817188376)*g + f32(0.6299787005)*b
	lr, mr, sr := cbrtf(l), cbrtf(m), cbrtf(s)
	return oklab{
		f32(0.2104542553)*lr + f32(0.7936177850)*mr - f32(0.0040720468)*sr,
		f32(1.9779984951)*lr - f32(2.4285922050)*mr + f32(0.4505937099)*sr,
		f32(0.0259040371)*lr + f32(0.7827717662)*mr - f32(0.8086757660)*sr,
	}
}

func oklabToLinear(c oklab) linRGB {
	lr := c.l + f32(0.3963377774)*c.a + f32(0.2158037573)*c.b
	mr := c.l - f32(0.1055613458)*c.a - f32(0.0638541728)*c.b
	sr := c.l - f32(0.0894841775)*c.a - f32(1.2914855480)*c.b
	l, m, s := lr*lr*lr, mr*mr*mr, sr*sr*sr
	return linRGB{
		f32(4.0767416621)*l - f32(3.3077115913)*m + f32(0.2309699292)*s,
		f32(-1.2684380046)*l + f32(2.6097574011)*m - f32(0.3413193965)*s,
		f32(-0.0041960863)*l - f32(0.7034186147)*m + f32(1.7076147010)*s,
	}
}

// oklch is OKLab in polar form, the hue in degrees.
type oklch struct{ l, chroma, hue float32 }

// lch is C = √(a² + b²) and h = atan2(b, a).
func (c oklab) lch() oklch {
	hue := atan2f(c.b, c.a) * degPerRad
	if hue < 0 {
		hue += 360
	}
	return oklch{c.l, hypotf(c.a, c.b), hue}
}

// lab is a = C cos h and b = C sin h.
func (c oklch) lab() oklab {
	at := sincosf(c.hue * radsPerDeg)
	return oklab{c.l, c.chroma * at.cos, c.chroma * at.sin}
}

type linRGB struct{ r, g, b float32 }

func (c oklch) lin() linRGB { return oklabToLinear(c.lab()) }

func (c linRGB) withinBounds() bool {
	in := func(v float32) bool { return v >= 0 && v <= 1 }
	return in(c.r) && in(c.g) && in(c.b)
}

func (c linRGB) clamp() linRGB {
	f := func(v float32) float32 { return min(max(v, 0), 1) }
	return linRGB{f(c.r), f(c.g), f(c.b)}
}

func (c linRGB) oklab() oklab { return linearToOklab(c.r, c.g, c.b) }

func distance(a, b oklab) float32 {
	dl, da, db := a.l-b.l, a.a-b.a, a.b-b.b
	return sqrtf(dl*dl + da*da + db*db)
}

// rgbFromOklabWithin is c cut in chroma at its lightness and hue until
// clipping lands within gamutJND, its clip also within slack of c's
// lightness: clipping alone turns hue, cutting alone jumps at a graze.
func rgbFromOklabWithin(c oklab, slack float32) RGB {
	if c.l >= 1.0 {
		return RGB{255, 255, 255}
	}
	if c.l <= 0.0 {
		return RGB{}
	}
	current := c.lch()
	clipped := current.lin()
	if !clipped.withinBounds() {
		var near bool
		clipped, _, near = current.clip(slack)
		if !near {
			clipped = current.cut(clipped, slack)
		}
	}
	return RGB{
		unitToU8(srgbFromLinear(clipped.r)),
		unitToU8(srgbFromLinear(clipped.g)),
		unitToU8(srgbFromLinear(clipped.b)),
	}
}

// clip is c clipped to gamut, how far from c that lands, and whether that is
// near: within gamutJND, and within slack of c's lightness.
func (c oklch) clip(slack float32) (linRGB, float32, bool) {
	clipped := c.lin().clamp()
	landed := clipped.oklab()
	miss := distance(landed, c.lab())
	d := landed.l - c.l
	if d < 0 {
		d = -d
	}
	return clipped, miss, miss < gamutJND && d < slack
}

// cut is the clip of c cut in chroma until it lands near, clipped (c's own clip)
// where no cut is left to try.
func (c oklch) cut(clipped linRGB, slack float32) linRGB {
	lo, hi := float32(0), c.chroma
	minInGamut := true
	for hi-lo > gamutEpsilon {
		c.chroma = f32((float64(lo) + float64(hi)) / 2) // f32::midpoint
		if minInGamut && c.lin().withinBounds() {
			lo = c.chroma
			continue
		}
		var miss float32
		var near bool
		clipped, miss, near = c.clip(slack)
		switch {
		case !near:
			hi = c.chroma
		case gamutJND-miss < gamutEpsilon:
			return clipped
		default:
			minInGamut = false
			lo = c.chroma
		}
	}
	return clipped
}
