package light

import (
	"math"

	"tuios-office/internal/scene/pix"
	"tuios-office/internal/scene/sky"
)

// Ordered dither: how a gradient is drawn on a pixel grid, the one threshold
// matrix both painters step by, never a soft blend. A ramp of several tones is
// flat bands with a dithered seam (Step); a gradient between two is dithered
// across its span (TakesNext).

// bayer4x4 is the 4x4 ordered (Bayer) threshold matrix. Its evenly-spread levels
// are why a dither reads as a smooth ramp rather than as noise or as banding.
var bayer4x4 = [4][4]uint8{{0, 8, 2, 10}, {12, 4, 14, 6}, {3, 11, 1, 9}, {15, 7, 13, 5}}

const (
	// bayerLevels is how many threshold levels bayer4x4 spreads.
	bayerLevels = 16
	// Period is the columns and rows after which an ordered dither repeats.
	Period = 4

	// FalloffTones is how many flat tones a falloff steps through from its peak
	// down, the seam between each pair dithered.
	FalloffTones = 3
	// Seam is the share of each band, at its top, that dithers into the next: a
	// whole band of dither reads as grain.
	Seam float32 = 0.3
)

// TakesNext is whether the pixel at (x, y) takes the next tone of an ordered
// dither covering coverage of its area.
func TakesNext(x, y int, coverage float32) bool { return below(x, y, level(coverage)) }

// level is coverage as one of the levels bayer4x4 draws.
func level(coverage float32) uint8 {
	return uint8(min(max(coverage, 0), 1) * bayerLevels)
}

func below(x, y int, level uint8) bool {
	return bayer4x4[mod(y)][mod(x)] < level
}

func mod(v int) int { return ((v % Period) + Period) % Period }

// Dithered is a value carried from one end to the other by an ordered dither:
// the pixel at (x, y) takes To where TakesNext would at the share, so a change
// draws as a growing share of pixels, never as a blend.
type Dithered[T any] struct {
	from, to T
	// level is the share of pixels on to, in bayer4x4's levels: all a dither can
	// draw, so equal levels draw equal pixels.
	level uint8
}

// NewDithered is to on share of the pixels, from on the rest.
func NewDithered[T any](from, to T, share float32) Dithered[T] {
	return Dithered[T]{from: from, to: to, level: level(share)}
}

// DitheredOf is the dither a sky Fade draws: its To on its Share of the pixels.
func DitheredOf[T any](f sky.Fade[T]) Dithered[T] { return NewDithered(f.From, f.To, f.Share) }

// TakesTo is whether the pixel at (x, y) takes To.
func (d Dithered[T]) TakesTo(x, y int) bool { return below(x, y, d.level) }

// At is the value the pixel at (x, y) takes.
func (d Dithered[T]) At(x, y int) T {
	if d.TakesTo(x, y) {
		return d.to
	}
	return d.from
}

// Ends is the value going and the value coming.
func (d Dithered[T]) Ends() [2]T { return [2]T{d.from, d.to} }

// AsSolid is the value every pixel takes; false while the dither splits them.
func (d Dithered[T]) AsSolid() (T, bool) {
	switch {
	case d.level == 0:
		return d.from, true
	case d.level >= bayerLevels:
		return d.to, true
	}
	var zero T
	return zero, false
}

// MapDithered is d with both values through f, at the same share.
func MapDithered[T, U any](d Dithered[T], f func(T) U) Dithered[U] {
	return Dithered[U]{from: f(d.from), to: f(d.to), level: d.level}
}

// Step is the whole tone a ramp stops along paints at (x, y): solid through each
// band, dithered into the next only across its top Seam.
func Step(stops float32, x, y int) int {
	whole := float32(math.Floor(float64(max(stops, 0))))
	intoSeam := (stops - whole - (1 - Seam)) / Seam
	n := int(whole)
	if intoSeam > 0 && TakesNext(x, y, intoSeam) {
		n++
	}
	return n
}

// Nearest is Step, rounding to the nearer tone: the Seam sits just below the
// midpoint between two, so a falloff keeps the reach its level gives it, where
// flooring would shave its faint outer ring off.
func Nearest(stops float32, x, y int) int { return Step(stops+0.5, x, y) }

// Stepped is lvl drawn at (x, y) as one of tones flat steps of peak, by Nearest.
func Stepped(lvl, peak float32, tones, x, y int) float32 {
	if peak <= 0 || lvl <= 0 {
		return 0
	}
	tone := peak / float32(tones)
	return float32(min(Nearest(lvl/tone, x, y), tones)) * tone
}

// SteppedColours is colors already stepped by a ramp level: a shade crosses a
// handful of tones, and scanning them per pixel is cheaper than the ramp's
// hashed memo.
type SteppedColours struct {
	level int
	seen  []steppedColour
}

type steppedColour struct{ from, stepped pix.RGB }

// NewSteppedColours steps colors level stops.
func NewSteppedColours(level int) *SteppedColours { return &SteppedColours{level: level} }

// Of is c stepped.
func (s *SteppedColours) Of(c pix.RGB) pix.RGB {
	for _, e := range s.seen {
		if e.from == c {
			return e.stepped
		}
	}
	stepped := c.Ramp(s.level)
	s.seen = append(s.seen, steppedColour{c, stepped})
	return stepped
}
