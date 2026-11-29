package light

import (
	"math"
	"testing"

	"tuios-agent-floor/internal/scene/pix"
	"tuios-agent-floor/internal/scene/world"
)

// A theme's falloff steps by its own tones, seam and matrix: five tones step a
// ramp in fifths, a seam of a whole band dithers all of it, and a matrix of
// equal thresholds takes the next tone everywhere at once.
func TestAThemesDitherIsItsOwn(t *testing.T) {
	fall := *officeLight().Falloff
	fall.FalloffTones, fall.Seam = 5, 1
	lit := &world.Light{Kind: "falloff", Falloff: &fall}
	const peak = 0.5
	fifths := map[float32]bool{}
	for y := range 4 {
		for x := range 4 {
			got := Stepped(lit, 0.21, peak, x, y)
			if tone := got / (peak / 5); math.Abs(float64(tone-float32(math.Round(float64(tone))))) >= 1e-4 {
				t.Fatalf("(%d,%d) gave %v, not a fifth of %v", x, y, got, peak)
			}
			fifths[got] = true
		}
	}
	if len(fifths) != 2 {
		t.Errorf("a level between two fifths paints %v, not both", fifths)
	}
	fall.Bayer = [4][4]uint8{{7, 7, 7, 7}, {7, 7, 7, 7}, {7, 7, 7, 7}, {7, 7, 7, 7}}
	for y := range 4 {
		for x := range 4 {
			if TakesNext(lit, x, y, 0.4) || !TakesNext(lit, x, y, 0.5) {
				t.Fatalf("(%d,%d) does not take the next tone at half and only then", x, y)
			}
		}
	}
}

func TestARampStepsThroughItsTonesAndNothingBetween(t *testing.T) {
	const peak = 0.6
	for y := range 8 {
		for x := range 8 {
			for i := range 21 {
				level := float32(peak) * float32(i) / 20
				got := Stepped(officeLight(), level, peak, x, y)
				tone := got / (peak / 3)
				if math.Abs(float64(tone-float32(math.Round(float64(tone))))) >= 1e-4 {
					t.Fatalf("%v at (%d,%d) gave %v, between tones", level, x, y, got)
				}
				if got < 0 || got > peak+1e-6 {
					t.Fatalf("%v at (%d,%d) gave %v, out of range", level, x, y, got)
				}
			}
		}
	}
}

// Flat rings: a level near a tone paints it across the whole tile; only the seam
// below the midpoint mixes in the next.
func TestALevelPaintsItsNearerToneFlatAndDithersOnlyTheSeam(t *testing.T) {
	const peak = 0.9
	lit := officeLight()
	tone, seam := float32(peak)/float32(lit.Falloff.FalloffTones), lit.Falloff.Seam
	tile := func(level float32) []float32 {
		out := make([]float32, 0, 16)
		for y := range 4 {
			for x := range 4 {
				out = append(out, Stepped(lit, level, peak, x, y))
			}
		}
		return out
	}
	all := func(s []float32, v float32) bool {
		for _, x := range s {
			if x != v {
				return false
			}
		}
		return true
	}
	seamStart := float32(1.5) - seam
	if !all(tile(tone*(seamStart-0.05)), tone) {
		t.Error("below the seam")
	}
	if !all(tile(tone*1.55), tone*2) {
		t.Error("past the midpoint")
	}
	upper := 0
	for _, v := range tile(tone * (seamStart + seam/2)) {
		switch v {
		case tone * 2:
			upper++
		case tone:
		default:
			t.Fatalf("mid-seam painted %v", v)
		}
	}
	if upper != 8 {
		t.Errorf("mid-seam dithers the two tones %d/16, not half and half", upper)
	}
}

// A band is one tone below its seam, mixed with the next across it.
func TestABandIsSolidButForItsSeam(t *testing.T) {
	lit := officeLight()
	for band := range 4 {
		for tenth := range 10 {
			stops := float32(band) + float32(tenth)/10
			seen := map[int]bool{}
			for y := range 8 {
				for x := range 8 {
					seen[Step(lit, stops, x, y)] = true
				}
			}
			if float32(tenth)/10 < 1-lit.Falloff.Seam {
				if len(seen) != 1 || !seen[band] {
					t.Errorf("%v is dithered off its seam: %v", stops, seen)
				}
			} else {
				for k := range seen {
					if k != band && k != band+1 {
						t.Errorf("%v: %v", stops, seen)
					}
				}
			}
		}
	}
}

// A level on a tone, however the ramp's division rounds it, paints that tone at
// every phase of the matrix.
func TestAnExactTonePaintsFlatAtEveryPhase(t *testing.T) {
	for _, c := range [][2]float32{{0.8 * 0.4 * (1 - 1.0/3), 0.8 * 0.4}, {0.3, 0.9}} {
		level, peak := c[0], c[1]
		want := Stepped(officeLight(), level, peak, 0, 0)
		for y := range 4 {
			for x := range 4 {
				if got := Stepped(officeLight(), level, peak, x, y); got != want {
					t.Errorf("%v at (%d,%d): %v, want %v", level, x, y, got, want)
				}
			}
		}
	}
}

func TestSteppedColoursAreRampedOnceAndRemembered(t *testing.T) {
	c := pix.RGB{R: 90, G: 120, B: 60}
	s := NewSteppedColours(-2)
	if got, want := s.Of(c), c.Ramp(-2); got != want {
		t.Errorf("%v, want %v", got, want)
	}
	if s.Of(c) != c.Ramp(-2) || len(s.seen) != 1 {
		t.Errorf("not remembered: %d entries", len(s.seen))
	}
}
