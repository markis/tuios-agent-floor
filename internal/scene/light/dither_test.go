package light

import (
	"math"
	"testing"

	"tuios-office/internal/scene/pix"
)

func TestARampStepsThroughItsTonesAndNothingBetween(t *testing.T) {
	const peak = 0.6
	for y := range 8 {
		for x := range 8 {
			for i := range 21 {
				level := float32(peak) * float32(i) / 20
				got := Stepped(level, peak, 3, x, y)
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
	const peak, tones = 0.9, 3
	tone := float32(peak) / tones
	tile := func(level float32) []float32 {
		out := make([]float32, 0, 16)
		for y := range 4 {
			for x := range 4 {
				out = append(out, Stepped(level, peak, tones, x, y))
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
	seamStart := float32(1.5) - Seam
	if !all(tile(tone*(seamStart-0.05)), tone) {
		t.Error("below the seam")
	}
	if !all(tile(tone*1.55), tone*2) {
		t.Error("past the midpoint")
	}
	seam := tile(tone * (seamStart + Seam/2))
	upper := 0
	for _, v := range seam {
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
	for band := range 4 {
		for tenth := range 10 {
			stops := float32(band) + float32(tenth)/10
			seen := map[int]bool{}
			for y := range 8 {
				for x := range 8 {
					seen[Step(stops, x, y)] = true
				}
			}
			if float32(tenth)/10 < 1-Seam {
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
		want := Stepped(level, peak, 3, 0, 0)
		for y := range 4 {
			for x := range 4 {
				if got := Stepped(level, peak, 3, x, y); got != want {
					t.Errorf("%v at (%d,%d): %v, want %v", level, x, y, got, want)
				}
			}
		}
	}
}

func TestADitheredValueTakesToOnItsShareOfAPeriod(t *testing.T) {
	for k := range 17 {
		d := NewDithered("from", "to", float32(k)/16)
		n := 0
		for y := range Period {
			for x := range Period {
				if d.At(x, y) == "to" {
					n++
				}
			}
		}
		if n != k {
			t.Errorf("share %d/16 drew %d pixels", k, n)
		}
	}
	if v, ok := NewDithered(1, 2, 0).AsSolid(); !ok || v != 1 {
		t.Errorf("share 0: %v %v", v, ok)
	}
	if v, ok := NewDithered(1, 2, 1).AsSolid(); !ok || v != 2 {
		t.Errorf("share 1: %v %v", v, ok)
	}
	if _, ok := NewDithered(1, 2, 0.5).AsSolid(); ok {
		t.Error("half is not solid")
	}
	d := MapDithered(NewDithered(1, 2, 0.5), func(v int) string { return string(rune('a' + v)) })
	if d.Ends() != [2]string{"b", "c"} {
		t.Errorf("ends %v", d.Ends())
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
