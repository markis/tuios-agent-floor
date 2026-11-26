package pix

import (
	"math"
	"slices"
	"testing"
)

// rampBases are mid gray, dark hair, skin, and red, blue and yellow, which a
// lit step pushes out of gamut; black and white have no darker or lighter.
var rampBases = []RGB{
	{128, 128, 128},
	{42, 26, 14},
	{232, 180, 138},
	{255, 0, 0},
	{0, 0, 255},
	{255, 255, 0},
}

// shades is base's whole ramp, from -MaxRampLevel to +MaxRampLevel.
func shades(base RGB) []RGB {
	out := rampRun(base, false, MaxRampLevel)
	slices.Reverse(out)
	out = append(out, base)
	return append(out, rampRun(base, true, MaxRampLevel)...)
}

func TestARampLevelIsThatStepOfItsWalk(t *testing.T) {
	for _, base := range rampBases {
		for i, shade := range shades(base) {
			n := i - MaxRampLevel
			if got := base.Ramp(n); got != shade {
				t.Errorf("%v level %d = %v, want %v", base, n, got, shade)
			}
		}
	}
}

func TestEveryRampLevelAPackMayDeclareIsLighterThanTheOneBelow(t *testing.T) {
	for _, base := range rampBases {
		if base.Ramp(0) != base {
			t.Errorf("%v level 0 = %v", base, base.Ramp(0))
		}
		l := shades(base)
		for i := 1; i < len(l); i++ {
			if !(l[i-1].Lightness() < l[i].Lightness()) {
				t.Errorf("%v: %v (%v) is not lighter than %v (%v)", base, l[i], l[i].Lightness(), l[i-1], l[i-1].Lightness())
			}
		}
	}
}

func TestEveryRampStepsThroughEverLighterDistinctColors(t *testing.T) {
	var levels []int
	for v := 0; v <= 255; v += 8 {
		levels = append(levels, v)
	}
	levels = append(levels, 255)
	white, black := RGB{255, 255, 255}, RGB{}
	for _, r := range levels {
		for _, g := range levels {
			for _, b := range levels {
				base := RGB{uint8(r), uint8(g), uint8(b)}
				s := shades(base)
				for i := 1; i < len(s); i++ {
					lo, hi := s[i-1], s[i]
					pinned := lo == hi && (lo == white || lo == black)
					rises := lo != hi && lo.Lightness() < hi.Lightness()
					if !pinned && !rises {
						t.Fatalf("%v: %v", base, s)
					}
				}
			}
		}
	}
}

func TestMixClampsItsFactor(t *testing.T) {
	a, b := RGB{10, 200, 30}, RGB{255, 0, 255}
	if a.Mix(b, -1) != a || a.Mix(b, 2) != b {
		t.Fatalf("Mix(-1) = %v, Mix(2) = %v", a.Mix(b, -1), a.Mix(b, 2))
	}
}

func TestLightnessRunsFromBlackToWhite(t *testing.T) {
	if l := (RGB{}).Lightness(); l != 0 {
		t.Errorf("black = %v", l)
	}
	if l := (RGB{255, 255, 255}).Lightness(); l != 1 {
		t.Errorf("white = %v", l)
	}
}

// The reference's float32 constants, as bits: a Go constant expression folds
// exactly and can land one bit away from the f32 the Rust computes.
func TestFloat32ConstantsAreThoseOfTheReference(t *testing.T) {
	for _, c := range []struct {
		name string
		got  float32
		bits uint32
	}{
		{"degPerRad", degPerRad, 0x42652ee1},
		{"radsPerDeg", radsPerDeg, 0x3c8efa35},
		{"pi32", pi32, 0x40490fdb},
		{"rampLightnessStep", rampLightnessStep, 0x3dcccccd},
		{"rampHuePull", rampHuePull, 0x3bc49ba6},
		{"rampWarmHueDeg", rampWarmHueDeg, 0x42a00000},
		{"gamutJND", gamutJND, 0x3ca3d70a},
		{"gamutEpsilon", gamutEpsilon, 0x38d1b717},
	} {
		if b := math.Float32bits(c.got); b != c.bits {
			t.Errorf("%s = %#x, want %#x", c.name, b, c.bits)
		}
	}
}

// Ottosson's polar form, the hue in degrees from 0 up to 360.
func TestThePolarFormIsThePublishedOne(t *testing.T) {
	for _, tc := range []struct {
		a, b, chroma, hue float32
	}{
		{0.1, 0, 0.1, 0},
		{0.1, 0.1, 0.14142136, 45},
		{0, 0.1, 0.1, 90},
		{-0.1, 0, 0.1, 180},
		{0, -0.1, 0.1, 270},
		{0.1, -0.1, 0.14142136, 315},
		{0.03, 0.04, 0.05, 53.130104},
	} {
		c := oklab{0.5, tc.a, tc.b}
		p := c.lch()
		near := func(x, y, by float32) bool { return x-y < by && y-x < by }
		if p.l != 0.5 || !near(p.chroma, tc.chroma, 1e-6) || !near(p.hue, tc.hue, 1e-3) {
			t.Errorf("(%v, %v) is %+v, want chroma %v at %v degrees", tc.a, tc.b, p, tc.chroma, tc.hue)
		}
		if back := p.lab(); back.l != 0.5 || !near(back.a, tc.a, 1e-6) || !near(back.b, tc.b, 1e-6) {
			t.Errorf("(%v, %v) comes back as %+v", tc.a, tc.b, back)
		}
	}
}
